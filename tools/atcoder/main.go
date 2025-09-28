package main

import (
	"errors"
	"flag"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/orchidee9392/CompetitiveProgramming-golang/tools/internal/scaffold"
)

const (
	abcPrefix             = "abc"
	expectedContestIDLen  = 6
	expectedContestDigits = 3
	defaultProblemsCSV    = "a,b,c,d"
	defaultTemplatePath   = "templates/main.go"
	defaultOutputRoot     = "contests"
	defaultServiceSubdir  = "atcoder"
	contestFlagUsage      = "Contest ID (e.g. abc300)"
)

type generatorConfig struct {
	ContestID    string
	Problems     []string
	TemplatePath string
	OutputRoot   string
	Force        bool
}

func main() {
	cfg := parseFlags()
	if err := run(cfg); err != nil {
		scaffold.Fatalf(err.Error())
	}
}

func parseFlags() generatorConfig {
	var (
		cfg         generatorConfig
		problemsCSV string
	)

	cfg.TemplatePath = defaultTemplatePath
	cfg.OutputRoot = filepath.Join(defaultOutputRoot, defaultServiceSubdir)
	problemsCSV = defaultProblemsCSV

	flag.StringVar(&cfg.ContestID, "contest", "", contestFlagUsage)
	flag.StringVar(&problemsCSV, "problems", problemsCSV, "Comma-separated list of problem labels")
	flag.StringVar(&cfg.TemplatePath, "template", cfg.TemplatePath, "Path to the Go template used for each problem")
	flag.StringVar(&cfg.OutputRoot, "out", cfg.OutputRoot, "Output directory root for generated sources")
	flag.BoolVar(&cfg.Force, "force", false, "Overwrite existing files")
	flag.Parse()

	if cfg.ContestID == "" && flag.NArg() > 0 {
		cfg.ContestID = flag.Arg(0)
	}

	cfg.ContestID = strings.ToLower(strings.TrimSpace(cfg.ContestID))
	cfg.Problems = scaffold.SplitCSV(problemsCSV, func(s string) string {
		return strings.ToLower(s)
	})
	return cfg
}

func run(cfg generatorConfig) error {
	if cfg.ContestID == "" {
		return fmt.Errorf("contest ID is required")
	}
	if err := validateContestID(cfg.ContestID); err != nil {
		return err
	}
	if len(cfg.Problems) == 0 {
		return fmt.Errorf("problem list is empty")
	}

	templateBytes, err := scaffold.LoadTemplate(cfg.TemplatePath)
	if err != nil {
		return err
	}

	contestRoot := filepath.Join(cfg.OutputRoot, cfg.ContestID)
	if err := scaffold.EnsureDir(contestRoot); err != nil {
		return err
	}

	for _, problem := range cfg.Problems {
		target := filepath.Join(contestRoot, problem+".go")
		if err := scaffoldProblem(contestRoot, problem, templateBytes, cfg.Force); err != nil {
			if errors.Is(err, scaffold.ErrAlreadyExists) {
				fmt.Printf("skip %s (already exists)\n", target)
				continue
			}
			return err
		}
	}

	fmt.Printf("Generated AtCoder ABC scaffolding for %s (%d problem(s))\n", cfg.ContestID, len(cfg.Problems))
	return nil
}

func validateContestID(id string) error {
	if !strings.HasPrefix(id, abcPrefix) {
		return fmt.Errorf("contest ID %q must start with %s", id, abcPrefix)
	}
	if len(id) != expectedContestIDLen {
		return fmt.Errorf("contest ID %q must be %s followed by %d digits", id, abcPrefix, expectedContestDigits)
	}
	digits := id[len(abcPrefix):]
	if len(digits) != expectedContestDigits {
		return fmt.Errorf("contest ID %q must provide exactly %d digits", id, expectedContestDigits)
	}
	if _, err := strconv.Atoi(digits); err != nil {
		return fmt.Errorf("contest ID %q must end with digits: %w", id, err)
	}
	return nil
}

func scaffoldProblem(root, problem string, template []byte, force bool) error {
	problem = strings.TrimSpace(problem)
	if problem == "" {
		return fmt.Errorf("encountered empty problem label")
	}

	target := filepath.Join(root, problem+".go")
	if err := scaffold.WriteFile(target, template, force); err != nil {
		return err
	}

	fmt.Printf("created %s\n", target)
	return nil
}
