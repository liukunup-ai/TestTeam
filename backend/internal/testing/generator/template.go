// Package generator provides test case generation functionality.
package generator

import (
	"fmt"
	"strings"
)

// Template represents a test case generation template.
type Template struct {
	Name            string
	Title           string
	Description     string
	Preconditions   string
	TestStepsFormat string
	ExpectedResult  string
	Priority        string
}

// Templates is a collection of predefined test case templates.
var Templates = map[string]*Template{
	"basic": {
		Name:          "basic",
		Title:         "验证 {feature} 基本功能",
		Description:   "验证 {feature} 的基本功能是否正常工作",
		Preconditions: "1. 系统正常运行\n2. 用户已登录\n3. {feature} 可用",
		TestStepsFormat: `1. 打开{feature}页面
2. 执行基本操作: {action}
3. 观察结果`,
		ExpectedResult: "{feature}功能正常,无错误",
		Priority:       "high",
	},
	"happy_path": {
		Name:          "happy_path",
		Title:         "{feature} 正常流程测试",
		Description:   "验证 {feature} 在正常流程下的功能",
		Preconditions: "1. 系统正常运行\n2. 用户已登录\n3. 具备{feature}使用权限",
		TestStepsFormat: `1. 进入{feature}功能页面
2. 按照正常流程进行操作
3. 验证每一步的结果
4. 完成整个流程`,
		ExpectedResult: "所有步骤正常执行,最终结果符合预期",
		Priority:       "high",
	},
	"edge_case": {
		Name:          "edge_case",
		Title:         "{feature} 边界条件测试",
		Description:   "验证 {feature} 在边界条件下的行为",
		Preconditions: "1. 系统正常运行\n2. 准备边界测试数据",
		TestStepsFormat: `1. 准备边界测试数据
2. 执行{feature}操作
3. 验证边界处理`,
		ExpectedResult: "边界条件处理正确",
		Priority:       "medium",
	},
	"error_handling": {
		Name:          "error_handling",
		Title:         "{feature} 错误处理测试",
		Description:   "验证 {feature} 在异常情况下的错误处理",
		Preconditions: "1. 系统正常运行\n2. 准备异常场景",
		TestStepsFormat: `1. 触发异常场景
2. 执行{feature}操作
3. 验证错误提示`,
		ExpectedResult: "正确显示错误信息,系统不崩溃",
		Priority:       "medium",
	},
	"ui_interaction": {
		Name:          "ui_interaction",
		Title:         "{feature} UI交互测试",
		Description:   "验证 {feature} 的用户界面交互",
		Preconditions: "1. 系统正常运行\n2. 浏览器正常",
		TestStepsFormat: `1. 打开{feature}页面
2. 测试各UI元素交互
3. 验证界面响应`,
		ExpectedResult: "UI交互正常,响应及时",
		Priority:       "low",
	},
	"data_validation": {
		Name:          "data_validation",
		Title:         "{feature} 数据校验测试",
		Description:   "验证 {feature} 的数据校验功能",
		Preconditions: "1. 系统正常运行\n2. 准备各类测试数据",
		TestStepsFormat: `1. 输入不同类型的测试数据
2. 执行{feature}操作
3. 验证数据校验结果`,
		ExpectedResult: "数据校验正确,非法数据被正确拦截",
		Priority:       "high",
	},
	"performance": {
		Name:          "performance",
		Title:         "{feature} 性能测试",
		Description:   "验证 {feature} 的响应时间",
		Preconditions: "1. 系统正常运行\n2. 准备测试数据",
		TestStepsFormat: `1. 执行{feature}操作
2. 记录响应时间
3. 验证性能指标`,
		ExpectedResult: "响应时间在可接受范围内",
		Priority:       "medium",
	},
	"security": {
		Name:          "security",
		Title:         "{feature} 安全测试",
		Description:   "验证 {feature} 的安全性",
		Preconditions: "1. 系统正常运行\n2. 准备安全测试用例",
		TestStepsFormat: `1. 执行安全相关操作
2. 验证权限控制
3. 检查敏感数据保护`,
		ExpectedResult: "安全机制正常工作",
		Priority:       "high",
	},
}

// GetTemplate returns a template by name.
func GetTemplate(name string) (*Template, bool) {
	t, ok := Templates[name]
	return t, ok
}

// ListTemplates returns all available template names.
func ListTemplates() []string {
	names := make([]string, 0, len(Templates))
	for name := range Templates {
		names = append(names, name)
	}
	return names
}

// Apply applies the template to a feature with given context.
func (t *Template) Apply(feature *Feature, action string) *TestCase {
	featureName := feature.Name
	if featureName == "" {
		featureName = "功能"
	}

	if action == "" {
		action = "基本操作"
	}

	tc := &TestCase{
		FeatureID:      feature.ID,
		Title:          t.applyTemplate(t.Title, featureName, action),
		Description:    t.applyTemplate(t.Description, featureName, action),
		Preconditions:  t.applyTemplate(t.Preconditions, featureName, action),
		TestSteps:      t.applyTemplate(t.TestStepsFormat, featureName, action),
		ExpectedResult: t.applyTemplate(t.ExpectedResult, featureName, action),
		Priority:       t.Priority,
		Status:         "draft",
	}

	return tc
}

func (t *Template) applyTemplate(format, featureName, action string) string {
	result := format
	result = strings.ReplaceAll(result, "{feature}", featureName)
	result = strings.ReplaceAll(result, "{action}", action)
	return result
}

// GenerateTitle generates a descriptive title for a test case.
func GenerateTitle(featureName, templateName, suffix string) string {
	if suffix != "" {
		return fmt.Sprintf("%s - %s - %s", featureName, templateName, suffix)
	}
	return fmt.Sprintf("%s - %s", featureName, templateName)
}
