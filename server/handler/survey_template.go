package handler

import (
	"net/http"

	"alist-gateway/database"
	"alist-gateway/middleware"
	"alist-gateway/model"

	"github.com/gin-gonic/gin"
)

// SurveyTemplate represents a pre-built survey template
type SurveyTemplate struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Category    string             `json:"category"`
	Icon        string             `json:"icon"`
	Questions   []TemplateQuestion `json:"questions"`
}

// TemplateQuestion represents a question in a template
type TemplateQuestion struct {
	QuestionType string `json:"question_type"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	Options      string `json:"options"` // JSON array string
	Required     bool   `json:"required"`
}

// builtinTemplates returns all pre-built survey templates
func builtinTemplates() []SurveyTemplate {
	return []SurveyTemplate{
		{
			ID:          "customer_satisfaction",
			Name:        "客户满意度调查",
			Description: "用于评估客户对产品或服务的满意程度，涵盖整体满意度、服务质量、响应速度等维度。",
			Category:    "满意度",
			Icon:        "Star",
			Questions: []TemplateQuestion{
				{QuestionType: "rating", Title: "您对我们的整体服务满意吗？", Description: "1-5星评分", Required: true},
				{QuestionType: "rating", Title: "您对产品质量的满意程度？", Description: "1-5星评分", Required: true},
				{QuestionType: "single_choice", Title: "您认为我们的响应速度如何？", Options: `["非常快","比较快","一般","比较慢","非常慢"]`, Required: true},
				{QuestionType: "single_choice", Title: "您是否会向他人推荐我们的服务？", Options: `["一定会","可能会","不确定","可能不会","一定不会"]`, Required: true},
				{QuestionType: "multi_choice", Title: "您最满意哪些方面？（可多选）", Options: `["产品质量","服务态度","响应速度","价格","售后支持","交付效率"]`, Required: false},
				{QuestionType: "text", Title: "您对我们有什么建议或意见？", Description: "开放性问题", Required: false},
			},
		},
		{
			ID:          "employee_engagement",
			Name:        "员工敬业度调查",
			Description: "评估员工对组织的投入程度、工作满意度和发展意愿，帮助管理层改善工作环境。",
			Category:    "人力资源",
			Icon:        "User",
			Questions: []TemplateQuestion{
				{QuestionType: "rating", Title: "您对当前工作的整体满意度？", Description: "1-5星评分", Required: true},
				{QuestionType: "single_choice", Title: "您认为自己的工作得到了认可吗？", Options: `["总是被认可","经常被认可","偶尔被认可","很少被认可","从未被认可"]`, Required: true},
				{QuestionType: "single_choice", Title: "您对公司的发展前景有信心吗？", Options: `["非常有信心","比较有信心","一般","信心不足","完全没有信心"]`, Required: true},
				{QuestionType: "single_choice", Title: "您觉得团队协作氛围如何？", Options: `["非常好","比较好","一般","比较差","非常差"]`, Required: true},
				{QuestionType: "multi_choice", Title: "您认为公司最需要改进的方面？（可多选）", Options: `["薪酬福利","晋升机会","培训发展","工作环境","管理方式","团队沟通","工作生活平衡"]`, Required: false},
				{QuestionType: "text", Title: "您对公司有什么建议？", Description: "开放性问题，您的反馈将帮助我们改进", Required: false},
			},
		},
		{
			ID:          "event_feedback",
			Name:        "活动反馈调查",
			Description: "收集参与者对活动的评价，包括内容质量、组织安排、场地设施等方面。",
			Category:    "活动",
			Icon:        "Calendar",
			Questions: []TemplateQuestion{
				{QuestionType: "single_choice", Title: "您对本次活动的整体评价？", Options: `["非常满意","满意","一般","不满意","非常不满意"]`, Required: true},
				{QuestionType: "rating", Title: "您对活动内容的质量评分？", Description: "1-5星评分", Required: true},
				{QuestionType: "rating", Title: "您对活动组织安排的评分？", Description: "1-5星评分", Required: true},
				{QuestionType: "single_choice", Title: "您是否会参加下次类似活动？", Options: `["一定会","可能会","不确定","可能不会","一定不会"]`, Required: true},
				{QuestionType: "multi_choice", Title: "您最喜欢的环节有哪些？（可多选）", Options: `["主题演讲","互动讨论","实操环节","社交时间","茶歇休息"]`, Required: false},
				{QuestionType: "text", Title: "您对下次活动有什么期望或建议？", Description: "", Required: false},
			},
		},
		{
			ID:          "product_feedback",
			Name:        "产品使用反馈",
			Description: "了解用户对产品的使用体验、功能满意度和改进建议。",
			Category:    "产品",
			Icon:        "Box",
			Questions: []TemplateQuestion{
				{QuestionType: "single_choice", Title: "您使用本产品多长时间了？", Options: `["不到1个月","1-3个月","3-6个月","6-12个月","1年以上"]`, Required: true},
				{QuestionType: "single_choice", Title: "您使用本产品的频率？", Options: `["每天","每周几次","每月几次","偶尔使用","很少使用"]`, Required: true},
				{QuestionType: "rating", Title: "您对产品的整体易用性评分？", Description: "1-5星评分", Required: true},
				{QuestionType: "multi_choice", Title: "您最常用的功能有哪些？（可多选）", Options: `["文件浏览","文件上传","文件下载","分享功能","搜索功能","其他"]`, Required: false},
				{QuestionType: "single_choice", Title: "您遇到过以下哪些问题？（可多选）", Options: `["加载速度慢","界面不友好","功能缺失","操作复杂","移动端体验差","没有遇到问题"]`, Required: false},
				{QuestionType: "text", Title: "您最希望增加或改进的功能是什么？", Description: "", Required: false},
				{QuestionType: "single_choice", Title: "您会向同事推荐本产品吗？", Options: `["一定会","可能会","不确定","可能不会","一定不会"]`, Required: true},
			},
		},
		{
			ID:          "health_screening",
			Name:        "健康信息登记",
			Description: "用于收集基本健康信息和习惯，适用于体检前登记或健康管理场景。",
			Category:    "健康",
			Icon:        "FirstAidKit",
			Questions: []TemplateQuestion{
				{QuestionType: "text", Title: "姓名", Description: "请输入您的真实姓名", Required: true},
				{QuestionType: "date", Title: "出生日期", Description: "", Required: true},
				{QuestionType: "single_choice", Title: "性别", Options: `["男","女","不愿透露"]`, Required: true},
				{QuestionType: "text", Title: "联系电话", Description: "请输入您的手机号码", Required: false},
				{QuestionType: "single_choice", Title: "您是否有以下慢性病史？", Options: `["无","高血压","糖尿病","心脏病","哮喘","其他"]`, Required: true},
				{QuestionType: "multi_choice", Title: "您的生活习惯？（可多选）", Options: `["规律运动","均衡饮食","充足睡眠","不吸烟","不饮酒","定期体检"]`, Required: false},
				{QuestionType: "text", Title: "您目前是否在服用任何药物？", Description: "如有请列出药物名称", Required: false},
				{QuestionType: "text", Title: "其他需要说明的健康情况", Description: "", Required: false},
			},
		},
		{
			ID:          "training_evaluation",
			Name:        "培训课程评估",
			Description: "评估培训课程的效果，帮助改进培训内容和方式。",
			Category:    "培训",
			Icon:        "Reading",
			Questions: []TemplateQuestion{
				{QuestionType: "rating", Title: "您对培训内容的实用性评分？", Description: "1-5星评分", Required: true},
				{QuestionType: "rating", Title: "您对讲师的授课水平评分？", Description: "1-5星评分", Required: true},
				{QuestionType: "single_choice", Title: "培训难度是否合适？", Options: `["太简单","偏简单","刚好","偏难","太难了"]`, Required: true},
				{QuestionType: "single_choice", Title: "培训时长安排是否合理？", Options: `["太短","偏短","刚好","偏长","太长"]`, Required: true},
				{QuestionType: "multi_choice", Title: "您认为培训中最有价值的部分？（可多选）", Options: `["理论知识","案例分析","实操练习","小组讨论","Q&A环节","讲义资料"]`, Required: false},
				{QuestionType: "single_choice", Title: "您会将本次培训推荐给同事吗？", Options: `["一定会","可能会","不确定","可能不会","一定不会"]`, Required: true},
				{QuestionType: "text", Title: "您对后续培训有什么建议或期望的主题？", Description: "", Required: false},
			},
		},
	}
}

type SurveyTemplateHandler struct{}

func NewSurveyTemplateHandler() *SurveyTemplateHandler {
	return &SurveyTemplateHandler{}
}

// ListTemplates returns all available survey templates
func (h *SurveyTemplateHandler) ListTemplates(c *gin.Context) {
	templates := builtinTemplates()

	// Return summary (without full questions) for list view
	type templateSummary struct {
		ID            string `json:"id"`
		Name          string `json:"name"`
		Description   string `json:"description"`
		Category      string `json:"category"`
		Icon          string `json:"icon"`
		QuestionCount int    `json:"question_count"`
	}

	summaries := make([]templateSummary, 0, len(templates))
	for _, t := range templates {
		summaries = append(summaries, templateSummary{
			ID:            t.ID,
			Name:          t.Name,
			Description:   t.Description,
			Category:      t.Category,
			Icon:          t.Icon,
			QuestionCount: len(t.Questions),
		})
	}

	middleware.RespondSuccess(c, gin.H{"templates": summaries})
}

// GetTemplate returns a single template with full question details
func (h *SurveyTemplateHandler) GetTemplate(c *gin.Context) {
	templateID := c.Param("template_id")
	templates := builtinTemplates()

	for _, t := range templates {
		if t.ID == templateID {
			middleware.RespondSuccess(c, gin.H{"template": t})
			return
		}
	}

	middleware.RespondError(c, http.StatusNotFound, "模板不存在")
}

// ApplyTemplate creates a new survey from a template
func (h *SurveyTemplateHandler) ApplyTemplate(c *gin.Context) {
	templateID := c.Param("template_id")

	var req struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	if err := middleware.BindJSON(c, &req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	// Find template
	templates := builtinTemplates()
	var tpl *SurveyTemplate
	for i := range templates {
		if templates[i].ID == templateID {
			tpl = &templates[i]
			break
		}
	}
	if tpl == nil {
		middleware.RespondError(c, http.StatusNotFound, "模板不存在")
		return
	}

	userID, _ := c.Get("user_id")

	// Use template name/description if not provided
	title := req.Title
	if title == "" {
		title = tpl.Name
	}
	desc := req.Description
	if desc == "" {
		desc = tpl.Description
	}

	// Create survey
	sv := &model.Survey{
		Title:          title,
		Description:    desc,
		Status:         model.SurveyDraft,
		AllowAnonymous: false,
		CreatedBy:      uint(userID.(uint)),
	}

	if err := database.Store.Surveys.CreateSurvey(sv); err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "从模板创建问卷失败")
		return
	}

	// Create questions from template
	for i, tq := range tpl.Questions {
		q := &model.Question{
			SurveyID:     sv.ID,
			QuestionType: model.QuestionType(tq.QuestionType),
			Title:        tq.Title,
			Description:  tq.Description,
			Options:      tq.Options,
			Required:     tq.Required,
			SortOrder:    i + 1,
		}
		if err := database.Store.Questions.CreateQuestion(q); err != nil {
			middleware.RespondError(c, http.StatusInternalServerError, "从模板创建题目失败")
			return
		}
	}

	// Return the created survey with questions
	questions := database.Store.Questions.FindBySurveyID(sv.ID)
	middleware.RespondCreated(c, gin.H{
		"survey":    sv,
		"questions": questions,
	})
}
