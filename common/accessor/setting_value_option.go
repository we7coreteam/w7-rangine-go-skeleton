package accessor

type SettingValueOption struct {
	Basic *Basic `json:"basic,omitempty"`
}

type Basic struct {
	Title string `json:"title"`
}
