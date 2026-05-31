package core

import (
	"bytes"
	"regexp"
)

type Config struct {
	Root     string
	Search   string
	Replace  string
	Workers  int
	Regex    bool
	DryRun   bool
	ShowDiff bool
	Silent   bool
}

type Replacer struct {
	regexMode bool
	search    []byte
	replace   []byte
	re        *regexp.Regexp
}

func NewReplacer(cfg Config) (*Replacer, error) {
	r := &Replacer{
		regexMode: cfg.Regex,
		search:    []byte(cfg.Search),
		replace:   []byte(cfg.Replace),
	}

	if cfg.Regex {
		re, err := regexp.Compile(cfg.Search)
		if err != nil {
			return nil, err
		}

		r.re = re
	}

	return r, nil
}

func (r *Replacer) Replace(data []byte) []byte {
	if r.regexMode {
		return r.re.ReplaceAll(data, r.replace)
	}

	return bytes.ReplaceAll(data, r.search, r.replace)
}
