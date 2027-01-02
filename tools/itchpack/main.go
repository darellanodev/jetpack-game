// Command itchpack builds the web game and makes a zip
// for itch.io. Run it from the project folder:
//
//	go run ./tools/itchpack [--skip-tests] <version>
package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

const usage = "usage: ./build_itch.sh [--skip-tests] <version>   (example: ./build_itch.sh 0.02)"

var validVersion = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z._-]*$`)

func main() {
	log.SetFlags(0)
	if err := run(os.Args[1:]); err != nil {
		log.Fatal("ERROR: ", err)
	}
}

func run(args []string) error {
	version, skipTests := "", false
	for _, arg := range args {
		switch {
		case arg == "--skip-tests":
			skipTests = true
		case version == "" && validVersion.MatchString(arg):
			version = arg
		default:
			return errors.New(usage)
		}
	}
	if version == "" {
		return errors.New(usage)
	}

	if !skipTests {
		fmt.Println("Running tests...")
		if err := goCommand(nil, "test", "./..."); err != nil {
			return fmt.Errorf("tests failed: %w", err)
		}
	}

	tmp, err := os.MkdirTemp("", "itchpack")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	bareVersion := strings.TrimPrefix(version, "v")

	fmt.Println("Building WebAssembly...")
	wasm := filepath.Join(tmp, "jetpackgame.wasm")
	env := []string{"GOOS=js", "GOARCH=wasm"}
	ldflags := fmt.Sprintf("-ldflags=-s -w -X main.appVersion=%s", bareVersion)
	if err := goCommand(env, "build", "-trimpath", ldflags, "-o", wasm, "."); err != nil {
		return fmt.Errorf("build failed: %w", err)
	}

	runtimeJS, err := wasmExec()
	if err != nil {
		return err
	}

	page, err := os.ReadFile(filepath.Join("itch", "index.html"))
	if err != nil {
		return err
	}
	page = bytes.ReplaceAll(page, []byte("{{VERSION}}"), []byte("v"+bareVersion))

	files := map[string][]byte{"index.html": page, "wasm_exec.js": runtimeJS}
	for name, path := range map[string]string{
		"jetpackgame.wasm": wasm,
		"style.css":        filepath.Join("itch", "style.css"),
		"LICENSE.txt":      "LICENSE",
	} {
		if files[name], err = os.ReadFile(path); err != nil {
			return err
		}
	}

	output := filepath.Join("dist", "mini-jetpack-itch-"+version+".zip")
	if err := writeZip(output, files); err != nil {
		return err
	}
	fmt.Println("Done:", output)
	return nil
}

func goCommand(env []string, args ...string) error {
	cmd := exec.Command("go", args...)
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

// wasmExec reads the wasm_exec.js file of your Go version.
func wasmExec() ([]byte, error) {
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return nil, err
	}
	root := strings.TrimSpace(string(out))
	// Go 1.24 moved the file from misc/wasm to lib/wasm.
	data, err := os.ReadFile(filepath.Join(root, "lib", "wasm", "wasm_exec.js"))
	if errors.Is(err, os.ErrNotExist) {
		data, err = os.ReadFile(filepath.Join(root, "misc", "wasm", "wasm_exec.js"))
	}
	return data, err
}

func writeZip(path string, files map[string][]byte) (err error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	out, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() { err = firstError(err, out.Close()) }()

	archive := zip.NewWriter(out)
	for name, data := range files {
		w, err := archive.Create(name)
		if err != nil {
			return err
		}
		if _, err := w.Write(data); err != nil {
			return err
		}
	}
	return archive.Close()
}

// firstError returns the first error. It works with old Go versions.
func firstError(a, b error) error {
	if a != nil {
		return a
	}
	return b
}
