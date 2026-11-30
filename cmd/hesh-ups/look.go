package main

import (
	"encoding/json"
	"regexp"
	"strings"
)

var hexColorRe = regexp.MustCompile(`^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$`)

// Composer plot chrome only. Overlay ignores this. Not grid teal or live olive.
var lookMarks = []string{
	"#ee6b6b", "#e09a4a", "#b4c84a", "#4ec99a",
	"#5aa8e8", "#7a8cf0", "#b67ae8", "#e87ab0",
}

type Look struct {
	FontSize   int    `json:"font_size"`
	FontWeight int    `json:"font_weight"`
	Fill       string `json:"fill"`
	Stroke     string `json:"stroke"`
	StrokeW    int    `json:"stroke_w"`
	Align      string `json:"align"`
	Fit        string `json:"fit"`
	Motion     string `json:"motion"`
	Mark       string `json:"mark,omitempty"`
}

func defaultLook() Look {
	return Look{
		FontSize: 24, FontWeight: 600,
		Fill: "#ffffff", Stroke: "#111111", StrokeW: 3,
		Align: "center", Fit: "shrink", Motion: "fade",
	}
}

func lookMarkOK(s string) bool {
	s = strings.ToLower(s)
	for _, m := range lookMarks {
		if s == m {
			return true
		}
	}
	return false
}

func (l *Look) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		*l = defaultLook()
		return nil
	}
	var r struct {
		FontSize   int    `json:"font_size"`
		FontWeight int    `json:"font_weight"`
		Fill       string `json:"fill"`
		Stroke     string `json:"stroke"`
		StrokeW    *int   `json:"stroke_w"`
		Align      string `json:"align"`
		Fit        string `json:"fit"`
		Motion     string `json:"motion"`
		Mark       string `json:"mark"`
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return err
	}
	sw := 3
	if r.StrokeW != nil {
		sw = *r.StrokeW
	}
	*l = Look{
		FontSize: r.FontSize, FontWeight: r.FontWeight,
		Fill: r.Fill, Stroke: r.Stroke, StrokeW: sw,
		Align: r.Align, Fit: r.Fit, Motion: r.Motion, Mark: r.Mark,
	}.norm()
	return nil
}

func (l Look) empty() bool {
	return l.FontSize == 0 && l.FontWeight == 0 && l.Fill == "" && l.Stroke == "" &&
		l.StrokeW == 0 && l.Align == "" && l.Fit == "" && l.Motion == "" && l.Mark == ""
}

func (l Look) norm() Look {
	d := defaultLook()
	if l.empty() {
		return d
	}
	if l.FontSize > 0 {
		d.FontSize = l.FontSize
	}
	if d.FontSize > 400 {
		d.FontSize = 400
	}
	if l.FontWeight > 0 {
		d.FontWeight = l.FontWeight
	}
	if l.Fill != "" {
		d.Fill = strings.ToLower(l.Fill)
	}
	if l.Stroke != "" {
		d.Stroke = strings.ToLower(l.Stroke)
	}
	// UnmarshalJSON already applied default 3 when the key was omitted.
	d.StrokeW = l.StrokeW
	if d.StrokeW < 0 {
		d.StrokeW = 0
	}
	if d.StrokeW > 20 {
		d.StrokeW = 20
	}
	if l.Align != "" {
		d.Align = l.Align
	}
	if l.Fit != "" {
		d.Fit = l.Fit
	}
	if l.Motion != "" {
		d.Motion = l.Motion
	}
	if l.Mark != "" {
		d.Mark = strings.ToLower(l.Mark)
	}
	return d
}

func validLook(l Look) (errKey, msg string) {
	l = l.norm()
	if !hexColorRe.MatchString(l.Fill) || !hexColorRe.MatchString(l.Stroke) {
		return "invalid_slot", "invalid look color"
	}
	if l.Mark != "" && !lookMarkOK(l.Mark) {
		return "invalid_slot", "invalid look mark"
	}
	switch l.Align {
	case "left", "center", "right":
	default:
		return "invalid_slot", "invalid look align"
	}
	switch l.Fit {
	case "shrink", "wrap", "ellipsis":
	default:
		return "invalid_slot", "invalid look fit"
	}
	switch l.Motion {
	case "fade", "slide", "scale":
	default:
		return "invalid_slot", "invalid look motion"
	}
	switch l.FontWeight {
	case 400, 600, 700:
	default:
		return "invalid_slot", "invalid look weight"
	}
	return "", ""
}

func encodeLook(l Look) string {
	b, _ := json.Marshal(l.norm())
	return string(b)
}

func decodeLook(s string) Look {
	if s == "" {
		return defaultLook()
	}
	var l Look
	if json.Unmarshal([]byte(s), &l) != nil {
		return defaultLook()
	}
	return l.norm()
}
