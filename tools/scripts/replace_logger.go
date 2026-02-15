package main

import (
	"io/ioutil"
	"log"
	"path/filepath"
	"strings"
)

func main() {
	root := "c:/Final/kobotrack/internal/handler"
	files, err := filepath.Glob(filepath.Join(root, "*.go"))
	if err != nil {
		log.Fatal(err)
	}
	for _, f := range files {
		b, err := ioutil.ReadFile(f)
		if err != nil {
			log.Printf("read %s: %v", f, err)
			continue
		}
		s := string(b)
		if !strings.Contains(s, "logging.Logger") {
			continue
		}
		s2 := strings.ReplaceAll(s, "logging.Logger.", "logging.FromContext(r.Context()).")
		if s2 == s {
			continue
		}
		if err := ioutil.WriteFile(f, []byte(s2), 0644); err != nil {
			log.Printf("write %s: %v", f, err)
		}
		log.Printf("patched %s", f)
	}
}
