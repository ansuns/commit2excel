package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"
	"time"
	_ "time/tzdata" // embed IANA timezone database (needed on Windows)

	"github.com/spf13/cobra"

	"commit2excel/internal/config"
	"commit2excel/internal/export"
	"commit2excel/internal/filter"
	"commit2excel/internal/gitlog"
	"commit2excel/internal/model"
	"commit2excel/internal/scheduler"
	"commit2excel/internal/svnlog"
)

var (
	cfgFile   string
	dateRange string
	startDate string
	endDate   string
	emails    string
	names     string
	outputDir string
)

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

var rootCmd = &cobra.Command{
	Use:   "commit2excel",
	Short: "批量读取 Git/SVN 提交记录并导出为 Excel",
}

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "立即执行一次导出",
	RunE:  runExport,
}

var scheduleCmd = &cobra.Command{
	Use:   "schedule",
	Short: "启动定时调度守护进程",
	RunE:  runSchedule,
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", "config.yaml", "配置文件路径")
	runCmd.Flags().StringVar(&dateRange, "date-range", "", "日期范围 (yesterday|today|all|custom)")
	runCmd.Flags().StringVar(&startDate, "start", "", "自定义开始日期 YYYY-MM-DD")
	runCmd.Flags().StringVar(&endDate, "end", "", "自定义结束日期 YYYY-MM-DD")
	runCmd.Flags().StringVar(&emails, "emails", "", "过滤邮箱，逗号分隔（覆盖配置）")
	runCmd.Flags().StringVar(&names, "names", "", "过滤姓名，逗号分隔（覆盖配置）")
	runCmd.Flags().StringVar(&outputDir, "output-dir", "", "导出目录（覆盖配置）")
	rootCmd.AddCommand(runCmd, scheduleCmd)
}

// loadConfig reads config and applies any CLI overrides.
func loadConfig() (*config.Config, error) {
	cfg, err := config.Load(cfgFile)
	if err != nil {
		return nil, err
	}
	if dateRange != "" {
		cfg.Export.DateRange = dateRange
	}
	if startDate != "" {
		cfg.Export.CustomStart = startDate
	}
	if endDate != "" {
		cfg.Export.CustomEnd = endDate
	}
	if emails != "" {
		cfg.Filter.AuthorEmails = splitTrimmed(emails)
	}
	if names != "" {
		cfg.Filter.AuthorNames = splitTrimmed(names)
	}
	if outputDir != "" {
		cfg.Export.OutputDir = outputDir
	}
	return cfg, nil
}

func splitTrimmed(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func runExport(_ *cobra.Command, _ []string) error {
	cfg, err := loadConfig()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	return doExport(cfg)
}

func runSchedule(_ *cobra.Command, _ []string) error {
	cfg, err := loadConfig()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	if !cfg.Scheduler.Enabled {
		return fmt.Errorf("scheduler disabled in config (set scheduler.enabled: true)")
	}
	s := scheduler.New(cfg, func() error { return doExport(cfg) })
	return s.Run()
}

func doExport(cfg *config.Config) error {
	from, to, err := parseDateRange(cfg)
	if err != nil {
		return fmt.Errorf("date range: %w", err)
	}

	rangeDesc := describeRange(cfg.Export.DateRange, from, to)
	log.Printf("[export] date_range=%s", rangeDesc)

	var allRecords []model.CommitRecord
	var results []model.RepoResult

	for _, repo := range cfg.Repositories {
		if !repo.Enabled {
			log.Printf("[skip]  %s (disabled)", repo.Name)
			continue
		}
		if repo.UpdateBeforeRead {
			log.Printf("[sync]  %s (%s)...", repo.Name, repo.Type)
			if err := updateRepoSource(repo); err != nil {
				log.Printf("[warn]  %s sync failed: %v (continue with local history)", repo.Name, err)
			} else {
				log.Printf("[sync]  %s updated", repo.Name)
			}
		}
		log.Printf("[read]  %s (%s)...", repo.Name, repo.Type)

		var recs []model.CommitRecord
		var readErr error

		switch strings.ToLower(repo.Type) {
		case "git":
			recs, readErr = gitlog.Read(repo.Name, repo.Path, repo.Branch, from, to)
		case "svn":
			recs, readErr = svnlog.Read(repo.Name, repo.Path, from, to)
		default:
			readErr = fmt.Errorf("unknown type %q", repo.Type)
		}

		res := model.RepoResult{RepoName: repo.Name}
		if readErr != nil {
			res.Err = readErr
			log.Printf("[FAIL]  %s: %v", repo.Name, readErr)
		} else {
			res.Success = true
			res.Records = len(recs)
			allRecords = append(allRecords, recs...)
			log.Printf("[OK]    %s: %d commits", repo.Name, len(recs))
		}
		results = append(results, res)
	}

	filtered := filter.Apply(allRecords, cfg.Filter)
	log.Printf("[filter] %d -> %d records", len(allRecords), len(filtered))

	printSummary(results)

	if len(filtered) == 0 {
		log.Printf("[warn]  no records to export")
		return nil
	}

	res, err := export.Write(filtered, cfg.Export.OutputDir)
	if err != nil {
		return fmt.Errorf("write excel: %w", err)
	}
	log.Printf("[done]  %s  (%d records)", res.FilePath, res.Total)
	return nil
}

func parseDateRange(cfg *config.Config) (from, to *time.Time, err error) {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	switch cfg.Export.DateRange {
	case "yesterday":
		y := today.AddDate(0, 0, -1)
		end := today.Add(-time.Second) // yesterday 23:59:59
		return &y, &end, nil

	case "today":
		return &today, &now, nil

	case "all":
		return nil, nil, nil

	case "custom":
		s := parseDay(cfg.Export.CustomStart)
		if s == nil {
			return nil, nil, fmt.Errorf("invalid custom_start %q (want YYYY-MM-DD)", cfg.Export.CustomStart)
		}
		e := parseDay(cfg.Export.CustomEnd)
		if e == nil {
			return nil, nil, fmt.Errorf("invalid custom_end %q (want YYYY-MM-DD)", cfg.Export.CustomEnd)
		}
		endOfDay := e.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
		return s, &endOfDay, nil

	default:
		return nil, nil, fmt.Errorf("unknown date_range %q (valid: yesterday|today|all|custom)", cfg.Export.DateRange)
	}
}

func parseDay(s string) *time.Time {
	t, err := time.ParseInLocation("2006-01-02", s, time.Local)
	if err != nil {
		return nil
	}
	return &t
}

func describeRange(label string, from, to *time.Time) string {
	if from == nil && to == nil {
		return "all"
	}
	if from != nil && to != nil {
		return fmt.Sprintf("%s ~ %s (%s)", from.Format("2006-01-02"), to.Format("2006-01-02"), label)
	}
	if from != nil {
		return fmt.Sprintf("%s ~ now (%s)", from.Format("2006-01-02"), label)
	}
	return label
}

func printSummary(results []model.RepoResult) {
	fmt.Println("\n-- Repository Summary ------------------------------------------")
	ok, fail := 0, 0
	for _, r := range results {
		if r.Success {
			ok++
			fmt.Printf("  [OK]   %-30s  %d commits\n", r.RepoName, r.Records)
		} else {
			fail++
			fmt.Printf("  [FAIL] %-30s  %v\n", r.RepoName, r.Err)
		}
	}
	fmt.Printf("  Total: %d OK / %d FAIL\n", ok, fail)
	fmt.Println("----------------------------------------------------------------")
}

func updateRepoSource(repo config.RepoConfig) error {
	repoType := strings.ToLower(repo.Type)
	var cmd *exec.Cmd

	switch repoType {
	case "git":
		cmd = exec.Command("git", "-C", repo.Path, "pull")
		cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	case "svn":
		cmd = exec.Command("svn", "update", repo.Path)
	default:
		return fmt.Errorf("unsupported repository type %q for sync", repo.Type)
	}

	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			return err
		}
		return fmt.Errorf("%w: %s", err, msg)
	}
	return nil
}
