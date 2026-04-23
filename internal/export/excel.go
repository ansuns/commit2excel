package export

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/xuri/excelize/v2"

	"commit2excel/internal/model"
)

// Result is returned after a successful export.
type Result struct {
	FilePath string
	Total    int
}

// Write exports records to an xlsx file inside outputDir.
func Write(records []model.CommitRecord, outputDir string) (Result, error) {
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return Result{}, fmt.Errorf("create output dir %q: %w", outputDir, err)
	}

	fileName := "commit_export_" + time.Now().Format("20060102_150405") + ".xlsx"
	filePath := filepath.Join(outputDir, fileName)

	f := excelize.NewFile()
	defer f.Close()

	if err := writeRawSheet(f, records); err != nil {
		return Result{}, fmt.Errorf("raw sheet: %w", err)
	}
	if err := writePersonSheet(f, records); err != nil {
		return Result{}, fmt.Errorf("person sheet: %w", err)
	}
	if err := writeRepoSheet(f, records); err != nil {
		return Result{}, fmt.Errorf("repo sheet: %w", err)
	}

	// Remove the default empty sheet
	f.DeleteSheet("Sheet1")

	if err := f.SaveAs(filePath); err != nil {
		return Result{}, fmt.Errorf("save %q: %w", filePath, err)
	}
	return Result{FilePath: filePath, Total: len(records)}, nil
}

// ── Sheet 1: raw commit data ──────────────────────────────────────────────────

func writeRawSheet(f *excelize.File, records []model.CommitRecord) error {
	const sheet = "原始数据"
	f.NewSheet(sheet)

	headers := []string{
		"序号", "仓库名称", "仓库类型", "提交ID",
		"作者姓名", "作者邮箱", "提交时间", "提交分支", "提交说明", "变更文件数",
	}
	hs := headerStyle(f)
	for col, h := range headers {
		cell := mustCell(col+1, 1)
		f.SetCellValue(sheet, cell, h)
		f.SetCellStyle(sheet, cell, cell, hs)
	}

	for row, r := range records {
		vals := []interface{}{
			row + 1,
			r.RepoName,
			r.RepoType,
			r.CommitID,
			r.AuthorName,
			r.AuthorEmail,
			r.CommitTime.Local().Format("2006-01-02 15:04:05"),
			r.Branch,
			r.Message,
			r.FilesChanged,
		}
		for col, v := range vals {
			f.SetCellValue(sheet, mustCell(col+1, row+2), v)
		}
	}

	colWidths(f, sheet, map[string]float64{
		"A": 6, "B": 22, "C": 10, "D": 42,
		"E": 18, "F": 32, "G": 22, "H": 16,
		"I": 60, "J": 12,
	})
	return nil
}

// ── Sheet 2: per-person summary ───────────────────────────────────────────────

type personKey struct{ name, email string }

func writePersonSheet(f *excelize.File, records []model.CommitRecord) error {
	const sheet = "按人员汇总"
	f.NewSheet(sheet)

	headers := []string{"序号", "作者姓名", "作者邮箱", "提交次数", "涉及仓库数"}
	hs := headerStyle(f)
	for col, h := range headers {
		cell := mustCell(col+1, 1)
		f.SetCellValue(sheet, cell, h)
		f.SetCellStyle(sheet, cell, cell, hs)
	}

	type stat struct {
		name, email string
		count       int
		repos       map[string]bool
	}
	statsMap := map[personKey]*stat{}
	var order []personKey
	for _, r := range records {
		k := personKey{r.AuthorName, r.AuthorEmail}
		if _, ok := statsMap[k]; !ok {
			statsMap[k] = &stat{name: r.AuthorName, email: r.AuthorEmail, repos: map[string]bool{}}
			order = append(order, k)
		}
		statsMap[k].count++
		statsMap[k].repos[r.RepoName] = true
	}

	for i, k := range order {
		s := statsMap[k]
		vals := []interface{}{i + 1, s.name, s.email, s.count, len(s.repos)}
		for col, v := range vals {
			f.SetCellValue(sheet, mustCell(col+1, i+2), v)
		}
	}
	colWidths(f, sheet, map[string]float64{"A": 6, "B": 20, "C": 32, "D": 12, "E": 14})
	return nil
}

// ── Sheet 3: per-repo summary ─────────────────────────────────────────────────

type repoKey struct{ name, rtype string }

func writeRepoSheet(f *excelize.File, records []model.CommitRecord) error {
	const sheet = "按仓库汇总"
	f.NewSheet(sheet)

	headers := []string{"序号", "仓库名称", "仓库类型", "提交次数", "活跃作者数"}
	hs := headerStyle(f)
	for col, h := range headers {
		cell := mustCell(col+1, 1)
		f.SetCellValue(sheet, cell, h)
		f.SetCellStyle(sheet, cell, cell, hs)
	}

	type stat struct {
		name, rtype string
		count       int
		authors     map[string]bool
	}
	statsMap := map[repoKey]*stat{}
	var order []repoKey
	for _, r := range records {
		k := repoKey{r.RepoName, r.RepoType}
		if _, ok := statsMap[k]; !ok {
			statsMap[k] = &stat{name: r.RepoName, rtype: r.RepoType, authors: map[string]bool{}}
			order = append(order, k)
		}
		statsMap[k].count++
		statsMap[k].authors[r.AuthorName] = true
	}

	for i, k := range order {
		s := statsMap[k]
		vals := []interface{}{i + 1, s.name, s.rtype, s.count, len(s.authors)}
		for col, v := range vals {
			f.SetCellValue(sheet, mustCell(col+1, i+2), v)
		}
	}
	colWidths(f, sheet, map[string]float64{"A": 6, "B": 24, "C": 10, "D": 12, "E": 14})
	return nil
}

// ── helpers ───────────────────────────────────────────────────────────────────

func mustCell(col, row int) string {
	cell, _ := excelize.CoordinatesToCellName(col, row)
	return cell
}

func headerStyle(f *excelize.File) int {
	style, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"4472C4"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", WrapText: false},
	})
	return style
}

func colWidths(f *excelize.File, sheet string, widths map[string]float64) {
	for col, w := range widths {
		f.SetColWidth(sheet, col, col, w)
	}
}
