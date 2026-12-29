package models

type MessageStruct struct {
	Role      string     `json:"role"`
	Content   string     `json:"content"`
	Reasoning string     `json:"reasoning"`
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
}

type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function ToolFunction `json:"function"`
}

type ToolFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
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
	Usage             UsageStruct     `json:"usage"`
}

//work structs

type ReadFileArgs struct {
	Path string `json:"path"`
}

type ListDirArgs struct {
	Path string `json:"path"`
}

type FetchURLArgs struct {
	URL   string `json:"url"`
	Limit int    `json:"limit"`
}
