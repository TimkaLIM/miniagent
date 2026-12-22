package models

type MessageStruct struct {
	Content   string `json:"content"`
	Role      string `json:"role"`
	Reasoning string `json:"reasoning"`
}

type ChoicesStruct struct {
	Index        int           `json:"index"`
	FinishReason string        `json:"finish_reason"`
	Message      MessageStruct `json:"message"`
}

type PromptTokensDetailsStruct struct {
	CachedTokens int `json:"cached_tokens"`
}

type CompletionTokensDetailsStruct struct {
	ReasoningTokens int `json:"reasoning_tokens"`
}

type UsageStruct struct {
	TotalTokens             int                           `json:"total_tokens"`
	PromptTokens            int                           `json:"prompt_tokens"`
	PromptTokensDetails     PromptTokensDetailsStruct     `json:"prompt_tokens_details"`
	CompletionTokens        int                           `json:"completion_tokens"`
	CompletionTokensDetails CompletionTokensDetailsStruct `json:"completion_tokens_details"`
	Cost                    float32                       `json:"cost"`
}

type LLMAnswer struct {
	ID                string          `json:"id"`
	Object            string          `json:"object"`
	Created           int             `json:"created"`
	Model             string          `json:"model"`
	Provider          string          `json:"provider"`
	SystemFingerPrint string          `json:"system_fingerprint"`
	ServiceTier       string          `json:"service_tier"`
	Choices           []ChoicesStruct `json:"choices"`
}
