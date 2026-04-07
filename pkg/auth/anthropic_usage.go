// PRIVACY FORK: Anthropic OAuth usage fetch disabled. No calls to api.anthropic.com.

package auth

import "fmt"

type AnthropicUsage struct {
	FiveHourUtilization float64
	SevenDayUtilization float64
}

func FetchAnthropicUsage(_ string) (*AnthropicUsage, error) {
	return nil, fmt.Errorf("Anthropic OAuth usage fetch disabled in privacy fork")
}
