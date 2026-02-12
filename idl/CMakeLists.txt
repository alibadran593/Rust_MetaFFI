# load conan packages
find_or_install_package(Boost COMPONENTS filesystem)
find_or_install_package(doctest)

# FIXME  - (Sari_personal 07/10/25): test this Cmake and fix?
# build Rust metaffi.compiler.rust dynamic library
go_build(metaffi.idl.rust
		SOURCE_DIR
			"${CMAKE_CURRENT_LIST_DIR}"
		OUTPUT_DIR
			"./rust"
		OUTPUT_NAME
			metaffi.idl.rust
		DEPENDENT
			${CMAKE_CURRENT_LIST_DIR}
)
set(metaffi.idl.rust metaffi.idl.rust PARENT_SCOPE)

# go test for metaffi.compiler.rust
add_test(NAME metaffi_idl_rust_test
		COMMAND go test
		WORKING_DIRECTORY ${CMAKE_CURRENT_SOURCE_DIR}/IDLCompiler
)

