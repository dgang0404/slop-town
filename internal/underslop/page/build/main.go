// SPDX-License-Identifier: GPL-3.0-or-later

// Command build remakes the WebAssembly the Underslop's page runs, from
// anywhere in the repository:
//
//	go run ./internal/underslop/page/build
//
// The result is committed, so building the game itself needs none of this.
package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	engine = "internal/underslop"
	source = engine + "/page/wasm"
	web    = engine + "/page/web"
	// stampFile says which source the committed WebAssembly was built from.
	stampFile = web + "/built-from.txt"
)

func main() {
	log.SetFlags(0)
	if err := build(); err != nil {
		log.Fatal(err)
	}
}

func goSays(args ...string) (string, error) {
	out, err := exec.Command("go", args...).Output()
	return strings.TrimSpace(string(out)), err
}

func build() error {
	module, err := goSays("env", "GOMOD")
	if err != nil {
		return err
	}
	root := filepath.Dir(module)
	goRoot, err := goSays("env", "GOROOT")
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp(os.Getenv("GOTMPDIR"), "underslop")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	built := filepath.Join(dir, "underslop.wasm")
	cmd := exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-ldflags=-s -w", "-o", built, "./"+source)
	cmd.Dir, cmd.Env, cmd.Stdout, cmd.Stderr = root, append(os.Environ(), "GOOS=js", "GOARCH=wasm"), os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return err
	}
	wasm, err := os.ReadFile(built)
	if err != nil {
		return err
	}
	var packed bytes.Buffer
	z, err := gzip.NewWriterLevel(&packed, gzip.BestCompression)
	if err != nil {
		return err
	}
	if _, err := z.Write(wasm); err != nil {
		return err
	}
	if err := z.Close(); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(root, web, "underslop.wasm.gz"), packed.Bytes(), 0o644); err != nil {
		return err
	}
	// Go's own loader has to come from the same Go as the build.
	for from, to := range map[string]string{"lib/wasm/wasm_exec.js": "wasm_exec.js", "LICENSE": "wasm_exec-LICENSE.txt"} {
		b, err := os.ReadFile(filepath.Join(goRoot, from))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(root, web, to), b, 0o644); err != nil {
			return err
		}
	}
	s, err := stamp(root)
	if err != nil {
		return err
	}
	fmt.Printf("Built %s/underslop.wasm.gz: %d KB, %d KB unpacked.\n", web, packed.Len()/1024, len(wasm)/1024)
	return os.WriteFile(filepath.Join(root, stampFile), []byte(s+"\n"), 0o644)
}

// stamp sums up the source the WebAssembly is built from.
func stamp(root string) (string, error) {
	sum := sha256.New()
	for _, dir := range []string{engine, engine + "/maps", source} {
		files, err := filepath.Glob(filepath.Join(root, dir, "*.go"))
		if err != nil {
			return "", err
		}
		for _, f := range files { // Glob sorts them.
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			b, err := os.ReadFile(f)
			if err != nil {
				return "", err
			}
			fmt.Fprintf(sum, "%s %d\n%s", filepath.Base(f), len(b), b)
		}
	}
	return fmt.Sprintf("%x", sum.Sum(nil)), nil
}
