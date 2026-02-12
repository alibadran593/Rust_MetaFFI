package main

import (
    "io"
    "os"
)

func copyFile(src, dst string) error {
    in, err := os.Open(src)
    if err != nil {
        return err
    }
    defer in.Close()

    out, err := os.Create(dst)
    if err != nil {
        return err
    }
    defer out.Close()

    if _, err := io.Copy(out, in); err != nil {
        return err
    }

    return nil
}

func moveFileCrossFS(src, dst string) error {
    if err := copyFile(src, dst); err != nil {
        return err
    }
    return os.Remove(src)
}

