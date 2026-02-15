package main

import (
	"fmt"
	"io/ioutil"
	"log"
	"path/filepath"
	"regexp"
	"strings"
)

func main() {
	root := "c:/Final/kobotrack/internal"
	files, err := filepath.Glob(filepath.Join(root, "**/*.go"))
	if err != nil {
		log.Fatal(err)
	}

	// Pattern to replace logging.Logger. with logging.FromContext(r.Context()).
	pat := regexp.MustCompile(`logging\.Logger\.`)

	for _, f := range files {
		// Skip logging, middleware dirs that manage the logger itself
		if strings.Contains(f, "logging") || strings.Contains(f, "middleware") {
			continue
		}

		b, err := ioutil.ReadFile(f)
		if err != nil {
			continue
		}
		s := string(b)
		if !strings.Contains(s, "logging.Logger") {
			continue
		}

		// Only replace if the file has 'func (h *Handler)' or 'func (h *AuthHandler)' or similar
		// indicating it's a handler method with r *http.Request
		if !strings.Contains(s, "func (h *") {
			continue
		}

		s2 := pat.ReplaceAllString(s, "logging.FromContext(r.Context()).")
		if s2 != s {
			if err := ioutil.WriteFile(f, []byte(s2), 0644); err != nil {
				log.Printf("write %s: %v", f, err)
			} else {
				fmt.Printf("patched %s\n", f)
			}
		}
	}
}
