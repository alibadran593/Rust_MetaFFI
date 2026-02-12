package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"text/template"

	"github.com/MetaFFI/plugin-sdk/compiler/go/IDL"
)

const VERSION = "main"

// --------------------------------------------------------------------
func getDynamicLibSuffix() string {
	switch runtime.GOOS {
	case "windows":
		return ".dll"
	case "darwin":
		return ".dylib"
	default: // We might need to make this more specific in the future
		return ".so"
	}
}

// --------------------------------------------------------------------
type GuestCompiler struct {
	def            *IDL.IDLDefinition
	outputDir      string
	outputFilename string
	blockName      string
	blockCode      string
}

// --------------------------------------------------------------------
func NewGuestCompiler() *GuestCompiler {
	return &GuestCompiler{}
}

// --------------------------------------------------------------------
func (this *GuestCompiler) Compile(definition *IDL.IDLDefinition, outputDir string, outputFilename string, guestOptions map[string]string) (err error) {

	if outputFilename == "" {
		outputFilename = definition.IDLSource
	}

	this.def = definition
	this.outputDir = outputDir
	this.outputFilename = outputFilename

	// generate code
	code, err := this.generateCode()
	if err != nil {
		return fmt.Errorf("Failed to generate guest code: %v", err)
	}

	err = this.buildDynamicLibrary(code)
	if err != nil {
		return fmt.Errorf("Failed to generate guest code: %v", err)
	}

	return nil

}

func (this *GuestCompiler) buildDynamicLibrary(code string) error {
	dir, err := os.MkdirTemp("", "metaffi_rust_compiler*")
	if err != nil {
		return err
	}

	dir = dir + string(os.PathSeparator)

	// initialize crate
	_, err = this.rustModInit(dir, "main")
	if err != nil {
		return err
	}

	// write lib.rs
	srcPath := filepath.Join(dir, "src", "lib.rs")
	err = os.WriteFile(srcPath, []byte(code), 0700)
	if err != nil {
		return err
	}

	// build
	_, err = this.rustBuild(dir, "main")
	return err
}

func (this *GuestCompiler) rustAddDeps(dir string) (string, error) {

	cargoAdd := func(crate string) (string, error) {
		cmd := exec.Command("cargo", "add", crate)
		cmd.Dir = dir

		var symbol string
		if runtime.GOOS == "windows" {
			symbol = ">"
		} else {
			symbol = "$"
		}

		fmt.Printf("%v%v %v\n", dir[:len(dir)-1], symbol, strings.Join(cmd.Args, " "))

		output, err := cmd.CombinedOutput()
		if err != nil {
			println(string(output))
			return "", fmt.Errorf("Failed adding Rust dependency in \"%v\" with error: %v.\nOutput:\n%v", dir, err, string(output))
		}

		return string(output), nil
	}

	_, err := cargoAdd("metaffi-sdk")
	if err != nil {
		return "", err
	}

	_, err = cargoAdd("some-other-crate")
	if err != nil {
		return "", err
	}

	return "", nil
}
func (this *GuestCompiler) rustModInit(dir string, crateName string) (string, error) {
	cmd := exec.Command("cargo", "init", "--lib", "--name", crateName, "--edition=2021", ".")
	cmd.Dir = dir

	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("Failed to initialize Rust crate: %v\nOutput:\n%s",
			err, string(output))
	}

	if err := os.WriteFile(filepath.Join(dir, "build.rs"),
		[]byte(RustBuildRsTemplate), 0644); err != nil {
		return "", err
	}

	cargoTomlPath := filepath.Join(dir, "Cargo.toml")
	cargoToml, err := os.ReadFile(cargoTomlPath)
	if err != nil {
		return "", err
	}

	extra := fmt.Sprintf(`
[lib]
name = "%s"
crate-type = ["cdylib"]

[build-dependencies]
cc = "1"
`, crateName)

	cargoToml = append(cargoToml, []byte(extra)...)

	if err := os.WriteFile(cargoTomlPath, cargoToml, 0644); err != nil {
		return "", err
	}

	runtimePath := "/code/metaffi4/rust_runtime"

	if err := addPathDependency(cargoTomlPath, "rust_runtime", runtimePath); err != nil {
		return "", err
	}

	// 3) Create minimal src/lib.rs
	if err := os.WriteFile(
		filepath.Join(dir, "src", "lib.rs"),
		[]byte(RustLibTemplate),
		0644,
	); err != nil {
		return "", err
	}

	// Copy user Rust module if exists
	src := filepath.Join(this.def.IDLFullPath)
	dst := filepath.Join(dir, "src", this.outputFilename+".rs")

	if fi, err := os.Stat(src); err == nil && !fi.IsDir() {
		if err := copyFile(src, dst); err != nil {
			fmt.Println("Failed to copy file:", err)
		}
	} else {
		fmt.Println("Skip copy: source does not exist:", src)
	}

	return string(output), nil
}

func (this *GuestCompiler) rustBuild(dir string, crateName string) (string, error) {
	// 1) Run `cargo build --release`
	buildCmd := exec.Command("cargo", "build", "--release", "--quiet")
	buildCmd.Env = append(os.Environ(),
		"RUSTFLAGS=-Awarnings",
	)
	buildCmd.Dir = dir

	var symbol string
	if runtime.GOOS == "windows" {
		symbol = ">"
	} else {
		symbol = "$"
	}

	cleanDir := strings.TrimSuffix(dir, "/")
	fmt.Printf("%v%v %v\n", cleanDir, symbol, strings.Join(buildCmd.Args, " "))

	output, err := buildCmd.CombinedOutput()
	if err != nil {
		return string(output), fmt.Errorf(
			"Failed building Rust foreign function in %q with error: %v.\nOutput:\n%v",
			dir, err, string(output),
		)
	}

	soPath := filepath.Join(dir, "target", "release",
		"lib"+crateName+getDynamicLibSuffix())

	finalPath := filepath.Join(this.outputDir, this.outputFilename+"_MetaFFIGuest"+getDynamicLibSuffix())

	// 5) Rename/move
	if err = moveFileCrossFS(soPath, finalPath); err != nil {
		return string(output), fmt.Errorf(
			"failed to move compiled library from %s to %s: %v",
			soPath, finalPath, err,
		)
	}

	return string(output), nil
}

func (this *GuestCompiler) generateCode() (string, error) {

	header, err := this.parseHeader()
	if err != nil {
		return "", err
	}

	imports, err := this.parseImports()
	if err != nil {
		return "", err
	}

	functionStubs, err := this.parseForeignFunctions()
	if err != nil {
		return "", err
	}

	guesthelp, err := this.parseGuestHelperFunctions()
	if err != nil {
		return "", err
	}

	res := header + imports + functionStubs + guesthelp

	return res, nil
}
func (this *GuestCompiler) parseForeignFunctions() (string, error) {

	tmpEntryPoint, err := template.New("foreignfuncs").Funcs(rusttemplatesFuncMap).Parse(GuestFunctionXLLRTemplate)
	if err != nil {
		return "", fmt.Errorf("Failed to parse GuestFunctionXLLRTemplate: %v", err)
	}

	bufEntryPoint := strings.Builder{}
	err = tmpEntryPoint.Execute(&bufEntryPoint, this.def)

	return bufEntryPoint.String(), err
}

func (this *GuestCompiler) parseGuestHelperFunctions() (string, error) {

	tmpEntryPoint, err := template.New("helper").Funcs(rusttemplatesFuncMap).Parse(GuestHelperFunctionsTemplate)
	if err != nil {
		return "", fmt.Errorf("Failed to parse GuestFunctionXLLRTemplate: %v", err)
	}

	bufEntryPoint := strings.Builder{}
	err = tmpEntryPoint.Execute(&bufEntryPoint, this.def)

	return bufEntryPoint.String(), err
}

func (this *GuestCompiler) parseHeader() (string, error) {
	tmp, err := template.New("headers").Parse(GuestHeaderTemplate)
	if err != nil {
		return "", fmt.Errorf("Failed to parse GuestHeaderTemplate: %v", err)
	}

	buf := strings.Builder{}
	err = tmp.Execute(&buf, this.def)

	return buf.String(), err
}

func (this *GuestCompiler) parseImports() (string, error) {

	// get all imports from the def file
	imports := struct {
		Imports []string
		Modules []*IDL.ModuleDefinition
	}{
		Imports: make([]string, 0),
		Modules: this.def.Modules,
	}

	set, err := GetImportsSet(this.def)
	if err != nil {
		return "", err
	}

	for k, _ := range set {
		imports.Imports = append(imports.Imports, k)
	}

	tmp, err := template.New("imports").Funcs(rusttemplatesFuncMap).Parse(GuestImportsTemplate)
	if err != nil {
		return "", fmt.Errorf("Failed to parse GuestImportsTemplate: %v", err)
	}

	buf := strings.Builder{}
	err = tmp.Execute(&buf, imports)
	importsCode := buf.String()

	return importsCode, err
}
func GetImportsSet(def *IDL.IDLDefinition) (map[string]bool, error) {
	set := make(map[string]bool)

	for _, m := range def.Modules {

		handleEntityPath := func(entityPath map[string]string) error {

			if pack, found := entityPath["package"]; found {
				_, err := os.Stat(entityPath["module"])

				if pack != `main` && err == nil {
					set[os.ExpandEnv(pack)] = true
				}
			}

			if mod, found := entityPath["module"]; found {

				if strings.Contains(strings.ToUpper(mod), "$PWD") {
					d, err := os.Getwd()
					if err != nil {
						return err
					}

					mod = strings.ReplaceAll(mod, "$PWD", d)
				}

				if strings.Contains(strings.ToUpper(mod), "%CD%") {
					d, err := os.Getwd()
					if err != nil {
						return err
					}

					mod = strings.ReplaceAll(mod, "$PWD", d)
				}

				mod = os.ExpandEnv(mod)
				if fi, _ := os.Stat(mod); fi == nil {
					set[os.ExpandEnv(mod)] = true
				}
			}

			return nil
		}

		for _, f := range m.Functions {
			err := handleEntityPath(f.EntityPath)
			if err != nil {
				return nil, err
			}
		}

		for _, c := range m.Classes {
			for _, cstr := range c.Constructors {
				err := handleEntityPath(cstr.EntityPath)
				if err != nil {
					return nil, err
				}
			}

			for _, meth := range c.Methods {
				err := handleEntityPath(meth.EntityPath)
				if err != nil {
					return nil, err
				}
			}

			if c.Releaser != nil {
				err := handleEntityPath(c.Releaser.EntityPath)
				if err != nil {
					return nil, err
				}
			}
		}
	}

	return set, nil
}
func (this *GuestCompiler) rustReplace(dir string, crateName string, cratePath string) error {
	// Path to Cargo.toml
	cargoFile := dir + "/Cargo.toml"

	// Format dependency entry
	replaceCmd := fmt.Sprintf("\n[dependencies]\n%v = { path = \"%v\" }\n", crateName, cratePath)

	fmt.Printf("Writing to %v the command: %v\n", cargoFile, replaceCmd)

	// Append to Cargo.toml
	f, err := os.OpenFile(cargoFile, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}

	_, err = f.Write([]byte(replaceCmd))
	if err != nil {
		return err
	}

	return f.Close()
}
func addPathDependency(cargoTomlPath, depName, depPath string) error {
	b, err := os.ReadFile(cargoTomlPath)
	if err != nil {
		return err
	}
	s := string(b)

	line := fmt.Sprintf(`%s = { path = "%s" }`, depName, depPath)

	// Already present? do nothing
	if strings.Contains(s, depName+" =") {
		return nil
	}

	// If [dependencies] exists, insert right after it
	if strings.Contains(s, "\n[dependencies]\n") {
		s = strings.Replace(s, "\n[dependencies]\n", "\n[dependencies]\n"+line+"\n", 1)
	} else {
		// otherwise append a new [dependencies] section
		s += "\n[dependencies]\n" + line + "\n"
	}

	return os.WriteFile(cargoTomlPath, []byte(s), 0644)
}
