package main

import "strings"

// Response types (trimmed to required fields).

type ProductDetailsResponse struct {
	SearchLocaleUsed *struct {
		Site     string `json:"Site"`
		Language string `json:"Language"`
		Currency string `json:"Currency"`
	} `json:"SearchLocaleUsed"`
	Product *Product `json:"Product"`
}

type Product struct {
	Description *struct {
		ProductDescription  string `json:"ProductDescription"`
		DetailedDescription string `json:"DetailedDescription"`
	} `json:"Description"`
	Manufacturer *struct {
		Id   int    `json:"Id"`
		Name string `json:"Name"`
	} `json:"Manufacturer"`
	ProductStatus *struct {
		Id     int    `json:"Id"`
		Status string `json:"Status"`
	} `json:"ProductStatus"`
	Parameters      []Parameter `json:"Parameters"`
	Classifications *struct {
		ReachStatus              string `json:"ReachStatus"`
		RohsStatus               string `json:"RohsStatus"`
		MoistureSensitivityLevel string `json:"MoistureSensitivityLevel"`
	} `json:"Classifications"`
}

type Parameter struct {
	ParameterId   int    `json:"ParameterId"`
	ParameterText string `json:"ParameterText"`
	ParameterType string `json:"ParameterType"`
	ValueId       string `json:"ValueId"`
	ValueText     string `json:"ValueText"`
}

// FindParamValue returns ValueText by ParameterText (case-insensitive).
func FindParamValue(params []Parameter, text string) string {
	needle := strings.ToLower(strings.TrimSpace(text))
	for _, p := range params {
		if strings.ToLower(strings.TrimSpace(p.ParameterText)) == needle {
			return p.ValueText
		}
	}
	return ""
}
