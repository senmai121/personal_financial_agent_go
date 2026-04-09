package models

// FinancialProfile holds user financial data (all fields optional)
type FinancialProfile struct {
	Age                            *int     `json:"age"`
	Occupation                     *string  `json:"occupation"`
	MonthlyIncome                  *float64 `json:"monthlyIncome"`
	MonthlyExpenses                *float64 `json:"monthlyExpenses"`
	TotalDebt                      *float64 `json:"totalDebt"`
	CurrentSavings                 *float64 `json:"currentSavings"`
	DesiredMonthlyRetirementIncome *float64 `json:"desiredMonthlyRetirementIncome"`
	DesiredRetirementAge           *int     `json:"desiredRetirementAge"`
	RiskTolerance                  *string  `json:"riskTolerance"`
}

type StartChatRequest struct {
	Profile FinancialProfile `json:"profile"`
}

type ContinueChatRequest struct {
	SessionID string `json:"sessionId" binding:"required"`
	Message   string `json:"message" binding:"required"`
}

type InvestmentPlanRequest struct {
	SessionID string `json:"sessionId" binding:"required"`
}

type ChatResponse struct {
	SessionID          string `json:"sessionId"`
	Message            string `json:"message"`
	IsAnalysisComplete bool   `json:"isAnalysisComplete"`
}

type InvestmentAllocationItem struct {
	Label       string  `json:"label"`
	Percentage  float64 `json:"percentage"`
	Description string  `json:"description"`
}

type InvestmentPlanResponse struct {
	SessionID   string                     `json:"sessionId"`
	Allocations []InvestmentAllocationItem `json:"allocations"`
	Summary     string                     `json:"summary"`
}

// OpenRouter internal models
type OpenRouterMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type OpenRouterRequest struct {
	Model       string              `json:"model"`
	Messages    []OpenRouterMessage `json:"messages"`
	MaxTokens   int                 `json:"max_tokens"`
	Temperature float64             `json:"temperature"`
}

type openRouterChoice struct {
	Message OpenRouterMessage `json:"message"`
}

type OpenRouterResponse struct {
	Choices []openRouterChoice `json:"choices"`
}
