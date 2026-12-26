// Command mailcert generates a CA and a server key pair for the local lab.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	tlslab "github.com/maneeshsagar/mail-mouse/internal/security/tls"
)

func main() {
	dir := flag.String("dir", "", "new private directory for the generated test certificates")
	flag.Parse()
	if *dir == "" || flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "use -dir with a new directory")
		os.Exit(1)
	}
	if err := generateFiles(*dir); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("Generated a local CA and server certificate for", tlslab.ServerName)
}

func generateFiles(dir string) error {
	material, err := tlslab.Generate(time.Now())
	if err != nil {
		return err
	}
	if err := os.Mkdir(dir, 0700); err != nil {
		return err
	}
	files := []struct {
		name string
		data []byte
	}{
		{"ca.pem", material.CA}, {"server.pem", material.Cert}, {"server.key", material.Key},
	}
	for _, file := range files {
		f, err := os.OpenFile(filepath.Join(dir, file.name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return err
		}
		_, writeErr := f.Write(file.data)
		closeErr := f.Close()
		if writeErr != nil {
			return writeErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}
