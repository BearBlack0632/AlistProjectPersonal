package handler

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"alist-gateway/database"
	"alist-gateway/middleware"
	"alist-gateway/model"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

type SurveyImportHandler struct{}

func NewSurveyImportHandler() *SurveyImportHandler {
	return &SurveyImportHandler{}
}

// ImportQuestions imports questions from an Excel file.
// Expected columns: Question Type | Title | Description | Options (comma-separated) | Required (yes/no)
func (h *SurveyImportHandler) ImportQuestions(c *gin.Context) {
	surveyIDStr := c.PostForm("survey_id")
	surveyID, err := strconv.ParseUint(surveyIDStr, 10, 64)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "无效的问卷ID")
		return
	}

	// Verify survey exists
	if _, ok := database.Store.Surveys.FindByID(uint(surveyID)); !ok {
		middleware.RespondError(c, http.StatusNotFound, "问卷不存在")
		return
	}

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "请上传文件")
		return
	}
	defer file.Close()

	// Validate file extension
	if !strings.HasSuffix(strings.ToLower(header.Filename), ".xlsx") {
		middleware.RespondError(c, http.StatusBadRequest, "仅支持 .xlsx 文件")
		return
	}

	// Read file into memory
	data, err := io.ReadAll(file)
	if err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "读取文件失败")
		return
	}

	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "解析Excel文件失败："+err.Error())
		return
	}
	defer f.Close()

	sheetName := f.GetSheetName(0)
	rows, err := f.GetRows(sheetName)
	if err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "读取工作表失败："+err.Error())
		return
	}

	if len(rows) < 2 {
		middleware.RespondError(c, http.StatusBadRequest, "文件至少需要包含表头行和一行数据")
		return
	}

	// Skip header row (row 0), parse data rows
	var created []model.Question
	for i, row := range rows {
		if i == 0 {
			continue // skip header
		}
		if len(row) < 2 {
			continue
		}

		qType := strings.TrimSpace(row[0])
		title := strings.TrimSpace(row[1])
		if title == "" {
			continue
		}

		// Validate question type (supports both English and Chinese)
		validTypes := map[string]string{
			"single_choice": "single_choice", "multi_choice": "multi_choice",
			"text": "text", "rating": "rating", "date": "date",
			"单选题": "single_choice", "多选题": "multi_choice",
			"填空题": "text", "评分": "rating", "评分题": "rating",
			"日期": "date", "日期题": "date", "填空": "text",
			"单选": "single_choice", "多选": "multi_choice",
		}
		mappedType, ok := validTypes[qType]
		if !ok {
			mappedType = "text" // default to text
		}
		qType = mappedType

		description := ""
		if len(row) > 2 {
			description = strings.TrimSpace(row[2])
		}

		options := ""
		if len(row) > 3 {
			optsRaw := strings.TrimSpace(row[3])
			if optsRaw != "" {
				// Convert comma-separated to JSON array
				opts := strings.Split(optsRaw, ",")
				jsonOpts := make([]string, 0, len(opts))
				for _, o := range opts {
					o = strings.TrimSpace(o)
					if o != "" {
						jsonOpts = append(jsonOpts, o)
					}
				}
				options = "[" + joinQuoted(jsonOpts) + "]"
			}
		}

		required := false
		if len(row) > 4 {
			reqStr := strings.TrimSpace(strings.ToLower(row[4]))
			required = reqStr == "yes" || reqStr == "true" || reqStr == "1" || reqStr == "是"
		}

		q := &model.Question{
			SurveyID:     uint(surveyID),
			QuestionType: model.QuestionType(qType),
			Title:        title,
			Description:  description,
			Options:      options,
			Required:     required,
			SortOrder:    len(created) + 1,
		}

		if err := database.Store.Questions.CreateQuestion(q); err != nil {
			middleware.RespondError(c, http.StatusInternalServerError, fmt.Sprintf("第 %d 行创建题目失败：%v", i+1, err))
			return
		}
		created = append(created, *q)
	}

	middleware.RespondCreated(c, gin.H{
		"imported": len(created),
		"questions": created,
	})
}

func joinQuoted(ss []string) string {
	result := ""
	for i, s := range ss {
		if i > 0 {
			result += ","
		}
		result += `"` + s + `"`
	}
	return result
}

// DownloadTemplate generates and serves an xlsx template file for question import.
func (h *SurveyImportHandler) DownloadTemplate(c *gin.Context) {
	f := excelize.NewFile()
	defer f.Close()

	sheetName := "题目"
	idx, _ := f.NewSheet(sheetName)
	f.SetActiveSheet(idx)
	// Remove default "Sheet1" if it exists
	if sheets := f.GetSheetList(); len(sheets) > 1 {
		for _, name := range sheets {
			if name != sheetName {
				f.DeleteSheet(name)
			}
		}
	}

	// Header row (Chinese)
	headers := []string{"题目类型", "题目标题", "描述", "选项（逗号分隔）", "是否必填（是/否）"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheetName, cell, h)
	}

	// Example rows (Chinese)
	examples := [][]interface{}{
		{"单选题", "您最喜欢的颜色？", "", "红色,蓝色,绿色", "是"},
		{"多选题", "请选择您的兴趣爱好", "", "阅读,运动,音乐,旅行", "否"},
		{"填空题", "请分享您的建议", "开放性问题", "", "是"},
		{"评分", "请为我们的服务评分", "1-5星", "", "是"},
		{"日期", "您的出生日期", "", "", "否"},
	}
	for r, row := range examples {
		for c, val := range row {
			cell, _ := excelize.CoordinatesToCellName(c+1, r+2)
			f.SetCellValue(sheetName, cell, val)
		}
	}

	// Style header row
	style, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "#FFFFFF"},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#4472C4"}, Pattern: 1},
	})
	for i := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellStyle(sheetName, cell, cell, style)
	}

	// Set column widths
	widths := []float64{18, 30, 25, 35, 18}
	for i, w := range widths {
		col, _ := excelize.ColumnNumberToName(i + 1)
		f.SetColWidth(sheetName, col, col, w)
	}

	// Write to buffer
	var buf bytes.Buffer
	if _, err := f.WriteTo(&buf); err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "生成模板失败")
		return
	}

	c.Header("Content-Disposition", "attachment; filename=问卷导入模板.xlsx")
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", buf.Bytes())
}
