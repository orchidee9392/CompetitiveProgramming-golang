package main

import (
	"errors"
	"flag"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/orchidee9392/CompetitiveProgramming-golang/tools/internal/scaffold"
)

const (
	defaultTemplatePath = "templates/main.go"
	defaultOutputRoot   = "contests"
	paizaServiceSubdir  = "paiza"
	paizaFlagUsage      = "Comma-separated Paiza problem codes (e.g. A100,B200)"
)

var problemCodePattern = regexp.MustCompile(`^[A-Z][0-9]{2,}$`)

type paizaConfig struct {
	Problems     []string
	TemplatePath string
	OutputRoot   string
	Force        bool
}

type paizaProblem struct {
	Code       string
	Difficulty string
}

func main() {
	cfg := parseFlags()
	if err := run(cfg); err != nil {
		scaffold.Fatalf(err.Error())
	}
}

func parseFlags() paizaConfig {
	var (
		cfg         paizaConfig
		problemsCSV string
	)

	cfg.TemplatePath = defaultTemplatePath
	cfg.OutputRoot = filepath.Join(defaultOutputRoot, paizaServiceSubdir)

	flag.StringVar(&problemsCSV, "problems", "", paizaFlagUsage)
	flag.StringVar(&cfg.TemplatePath, "template", cfg.TemplatePath, "Path to the Go template used for each problem")
	flag.StringVar(&cfg.OutputRoot, "out", cfg.OutputRoot, "Output directory root for generated sources")
	flag.BoolVar(&cfg.Force, "force", false, "Overwrite existing files")
	flag.Parse()

	cfg.Problems = scaffold.SplitCSV(problemsCSV, func(s string) string {
		return strings.ToUpper(s)
	})
	if len(cfg.Problems) == 0 {
		cfg.Problems = append(cfg.Problems, flag.Args()...)
	}

	for i, code := range cfg.Problems {
		cfg.Problems[i] = strings.ToUpper(strings.TrimSpace(code))
	}

	return cfg
}

func run(cfg paizaConfig) error {
	if len(cfg.Problems) == 0 {
		return fmt.Errorf("at least one Paiza problem code is required")
	}

	problems, err := validateProblems(cfg.Problems)
	if err != nil {
		return err
	}

	templateBytes, err := scaffold.LoadTemplate(cfg.TemplatePath)
	if err != nil {
		return err
	}

	for _, problem := range problems {
		dir := filepath.Join(cfg.OutputRoot, problem.Code)
		target := filepath.Join(dir, "main.go")
		if err := scaffoldProblem(cfg.OutputRoot, problem, templateBytes, cfg.Force); err != nil {
			if errors.Is(err, scaffold.ErrAlreadyExists) {
				fmt.Printf("skip %s (already exists)\n", target)
				continue
			}
			return err
		}
	}

	fmt.Printf("Generated Paiza scaffolding for %d problem(s)\n", len(problems))
	return nil
}

func validateProblems(codes []string) ([]paizaProblem, error) {
	var problems []paizaProblem
	for _, code := range codes {
		code = strings.TrimSpace(strings.ToUpper(code))
		if code == "" {
			return nil, fmt.Errorf("encountered empty problem code")
		}
		if !problemCodePattern.MatchString(code) {
			return nil, fmt.Errorf("invalid Paiza problem code %q", code)
		}
		problems = append(problems, paizaProblem{Code: code, Difficulty: code[:1]})
	}
	return problems, nil
}

func scaffoldProblem(root string, problem paizaProblem, template []byte, force bool) error {
	baseDir := filepath.Join(root, problem.Code)
	if err := scaffold.EnsureDir(baseDir); err != nil {
		return err
	}

	target := filepath.Join(baseDir, "main.go")
	if err := scaffold.WriteFile(target, template, force); err != nil {
		return err
	}

	fmt.Printf("created %s\n", target)
	return nil
}
