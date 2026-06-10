package main

type coin struct {
	ID     int    `json:"id"`
	URL    string `json:"url"`
	Title  string `json:"title"`
	Issuer struct {
		Code string `json:"code"`
		Name string `json:"name"`
	} `json:"issuer"`
	MinYear int `json:"min_year"`
	MaxYear int `json:"max_year"`
	Ruler   []struct {
	} `json:"ruler"`
	Value struct {
		Text         string  `json:"text"`
		NumericValue float64 `json:"numeric_value"`
		Currency     struct {
		} `json:"currency"`
	} `json:"value"`
	Demonetization struct {
		IsDemonetized bool `json:"is_demonetized"`
	} `json:"demonetization"`
	Shape       string `json:"shape"`
	Composition struct {
		Text string `json:"text"`
	} `json:"composition"`
	Technique struct {
		Text string `json:"text"`
	} `json:"technique"`
	Obverse struct {
		Engravers            []interface{} `json:"engravers"`
		Description          string        `json:"description"`
		Lettering            string        `json:"lettering"`
		LetteringScripts     []interface{} `json:"lettering_scripts"`
		UnabridgedLegend     string        `json:"unabridged_legend"`
		LetteringTranslation string        `json:"lettering_translation"`
		Picture              string        `json:"picture"`
		Thumbnail            string        `json:"thumbnail"`
		PictureCopyright     string        `json:"picture_copyright"`
		PictureCopyrightURL  string        `json:"picture_copyright_url"`
	} `json:"obverse"`
	Reverse struct {
		Engravers           []interface{} `json:"engravers"`
		Description         string        `json:"description"`
		Lettering           string        `json:"lettering"`
		LetteringScripts    []interface{} `json:"lettering_scripts"`
		Picture             string        `json:"picture"`
		Thumbnail           string        `json:"thumbnail"`
		PictureCopyright    string        `json:"picture_copyright"`
		PictureCopyrightURL string        `json:"picture_copyright_url"`
	} `json:"reverse"`
	Comments   string   `json:"comments"`
	Tags       []string `json:"tags"`
	References []struct {
	} `json:"references"`
	Weight      float64 `json:"weight"`
	Size        float64 `json:"size"`
	Thickness   float64 `json:"thickness"`
	Orientation string  `json:"orientation"`
	Edge        struct {
		Description string `json:"description"`
	} `json:"edge"`
	Mints []struct {
	} `json:"mints"`
	Category string `json:"category"`
	Type     string `json:"type"`
}
