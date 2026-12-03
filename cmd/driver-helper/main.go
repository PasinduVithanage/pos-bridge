package main

import (
	"flag"
	"fmt"
	"github.com/terracode/pos-device-bridge/internal/drivers"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	pkg := flag.String("package", "", "verified driver package path")
	sha := flag.String("sha256", "", "expected SHA-256")
	confirm := flag.Bool("confirm-install", false, "confirm explicit install request")
	flag.Parse()
	if !*confirm || *pkg == "" || *sha == "" {
		fatal("explicit --confirm-install, --package and --sha256 are required")
	}
	abs, err := filepath.Abs(*pkg)
	if err != nil {
		fatal(err.Error())
	}
	ext := strings.ToLower(filepath.Ext(abs))
	if ext != ".inf" {
		fatal("only verified INF packages are supported by this helper")
	}
	if err = drivers.VerifySHA256(abs, *sha); err != nil {
		fatal(err.Error())
	}
	cmd := exec.Command("pnputil.exe", "/add-driver", abs, "/install")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	if err = cmd.Run(); err != nil {
		fatal(err.Error())
	}
	fmt.Println("Driver installation completed; recheck the device.")
}
func fatal(v string) { fmt.Fprintln(os.Stderr, "posbridge-driver-helper:", v); os.Exit(1) }
