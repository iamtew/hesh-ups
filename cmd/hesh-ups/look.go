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

var lookFonts = []string{
	"inter", "oswald", "montserrat", "rubik", "playfair", "jetbrains", "outfit",
}

// Heart is one hearts card. Fill is one color. Fills is a 2–3 stop gradient;
// Dir is up, down, left, or right. Every heart draws as Classic.
type Heart struct {
	Fill    string   `json:"fill,omitempty"`
	Fills   []string `json:"fills,omitempty"`
	Dir     string   `json:"dir,omitempty"`
	Stroke  string   `json:"stroke"`
	StrokeW int      `json:"stroke_w"`
}

func defaultHeart() Heart {
	return Heart{Fill: "#ee6b6b", Stroke: "#111111", StrokeW: 0}
}

func builtinHeart(name string) Heart {
	h := defaultHeart()
	switch name {
	case "round":
		h.Fill = "#e87ab0"
	case "slim":
		h.Fill = "#b67ae8"
	}
	return h
}

type Look struct {
	Font         string   `json:"font"`
	FontSize     int      `json:"font_size"`
	FontWeight   int      `json:"font_weight"`
	Fill         string   `json:"fill"`
	Stroke       string   `json:"stroke"`
	StrokeW      int      `json:"stroke_w"`
	Shadow       string   `json:"shadow,omitempty"`   // text: #rgb / #rrggbb; omitted when shadow_w is 0
	ShadowW      int      `json:"shadow_w,omitempty"` // text: 0–20; 0 = no slot shadow
	Align        string   `json:"align"`
	VAlign       string   `json:"v_align"`
	Fit          string   `json:"fit"`
	Motion       string   `json:"motion"`     // In
	MotionOut    string   `json:"motion_out"` // Out; empty matches In
	MotionMS     int      `json:"motion_ms"`  // Time; omitted is 200, 0 is a cut
	motionMSSet  bool     // motion_ms was in the JSON
	MotionFrom   string   `json:"motion_from"` // slide In edge; empty is bottom
	MotionTo     string   `json:"motion_to"`   // slide Out edge; empty is bottom
	Mark         string   `json:"mark,omitempty"`
	Primary      string   `json:"primary,omitempty"` // theme plate; empty = theme CSS
	Accent       string   `json:"accent,omitempty"`  // theme highlight; empty = theme CSS
	Aim          int      `json:"aim,omitempty"`     // confetti: degrees clockwise from the right; 0 is right
	aimSet       bool     // aim was in the JSON; omitted means 12 o'clock
	Spread       int      `json:"spread,omitempty"`  // confetti: full cone, 1–180; 0 = unset
	Density      int      `json:"density,omitempty"` // confetti: pieces, or pieces per second; 0 = unset
	Speed        int      `json:"speed,omitempty"`   // confetti: px/s; 0 = unset
	Size         int      `json:"size,omitempty"`    // confetti: piece length px; emote: edge px; smoke: hundredths of 1×; 0 = unset
	Colors       []string `json:"colors,omitempty"`  // confetti and smoke palette
	Width        int      `json:"width,omitempty"`   // smoke: horizontal spawn spread px; 0 is none
	widthSet     bool     // width was in the JSON; omitted means 60
	Turbulence   int      `json:"turbulence,omitempty"` // smoke: sway and drift, 0–100; 0 is still
	turbSet      bool     // turbulence was in the JSON; omitted means 30
	Lifetime     int      `json:"lifetime,omitempty"` // smoke: puff life in seconds; 0 = unset
	Style        string   `json:"style,omitempty"`    // emote: rain | burst
	Linger       bool     `json:"linger,omitempty"`   // emote: stay and settle; default off
	Faces        string   `json:"faces,omitempty"`    // emote: one | these | all
	Emotes       []string `json:"emotes,omitempty"`   // emote: set/code, set is channel or global
	HeartOn      []string `json:"heart_on,omitempty"` // hearts: old built-in names; read migrates into Hearts
	Hearts       []Heart  `json:"hearts,omitempty"`   // hearts: 1–6 cards. Not Fill/Stroke/StrokeW
	Opacity      int      `json:"opacity,omitempty"`  // text, image, gif, video, wash: 0–100; omitted is 100
	opacitySet   bool
	MediaFit     string `json:"media_fit,omitempty"`  // image, gif, video: contain | cover; omitted is contain
	Thickness    int    `json:"thickness,omitempty"`  // spin: hundredths; 0 = unset
	Spin         string `json:"spin,omitempty"`       // spin: y | x | tumble | still
	SpinSpeed    int    `json:"spin_speed,omitempty"` // spin: hundredths, bipolar; 0 is still
	spinSpeedSet bool
}

func defaultLook() Look {
	return Look{
		Font: "inter", FontSize: 24, FontWeight: 600,
		Fill: "#ffffff", Stroke: "#111111", StrokeW: 3,
		Shadow: "#111111", ShadowW: 0,
		Align: "center", VAlign: "middle", Fit: "shrink",
		Motion: "fade", MotionOut: "fade", MotionMS: 200, motionMSSet: true,
		MotionFrom: "bottom", MotionTo: "bottom",
		Opacity: 100, MediaFit: "contain",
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
		Font       string   `json:"font"`
		FontSize   int      `json:"font_size"`
		FontWeight int      `json:"font_weight"`
		Fill       string   `json:"fill"`
		Stroke     string   `json:"stroke"`
		StrokeW    *int     `json:"stroke_w"`
		Shadow     string   `json:"shadow"`
		ShadowW    int      `json:"shadow_w"`
		Align      string   `json:"align"`
		VAlign     string   `json:"v_align"`
		Fit        string   `json:"fit"`
		Motion     string   `json:"motion"`
		MotionOut  string   `json:"motion_out"`
		MotionMS   *int     `json:"motion_ms"`
		MotionFrom string   `json:"motion_from"`
		MotionTo   string   `json:"motion_to"`
		Mark       string   `json:"mark"`
		Primary    string   `json:"primary"`
		Accent     string   `json:"accent"`
		Aim        *int     `json:"aim"`
		Spread     int      `json:"spread"`
		Density    int      `json:"density"`
		Speed      int      `json:"speed"`
		Size       int      `json:"size"`
		Colors     []string `json:"colors"`
		Width      *int     `json:"width"`
		Turbulence *int     `json:"turbulence"`
		Lifetime   int      `json:"lifetime"`
		Style      string   `json:"style"`
		Linger     bool     `json:"linger"`
		Faces      string   `json:"faces"`
		Emotes     []string `json:"emotes"`
		HeartOn    []string `json:"heart_on"`
		Hearts     []Heart  `json:"hearts"`
		Opacity    *int     `json:"opacity"`
		MediaFit   string   `json:"media_fit"`
		Thickness  int      `json:"thickness"`
		Spin       string   `json:"spin"`
		SpinSpeed  *int     `json:"spin_speed"`
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return err
	}
	sw := 3
	if r.StrokeW != nil {
		sw = *r.StrokeW
	}
	aim := 0
	if r.Aim != nil {
		aim = *r.Aim
	}
	width := 0
	if r.Width != nil {
		width = *r.Width
	}
	turb := 0
	if r.Turbulence != nil {
		turb = *r.Turbulence
	}
	ms := 0
	if r.MotionMS != nil {
		ms = *r.MotionMS
	}
	op := 100
	opSet := false
	if r.Opacity != nil {
		op = *r.Opacity
		opSet = true
	}
	spinSpeed := 0
	spinSpeedSet := false
	if r.SpinSpeed != nil {
		spinSpeed = *r.SpinSpeed
		spinSpeedSet = true
	}
	*l = Look{
		Font: r.Font, FontSize: r.FontSize, FontWeight: r.FontWeight,
		Fill: r.Fill, Stroke: r.Stroke, StrokeW: sw,
		Shadow: r.Shadow, ShadowW: r.ShadowW,
		Align: r.Align, VAlign: r.VAlign, Fit: r.Fit, Motion: r.Motion, Mark: r.Mark,
		MotionOut: r.MotionOut, MotionMS: ms, motionMSSet: r.MotionMS != nil,
		MotionFrom: r.MotionFrom, MotionTo: r.MotionTo,
		Primary: r.Primary, Accent: r.Accent,
		Aim: aim, aimSet: r.Aim != nil, Spread: r.Spread, Density: r.Density, Speed: r.Speed, Size: r.Size, Colors: r.Colors,
		Width: width, widthSet: r.Width != nil, Turbulence: turb, turbSet: r.Turbulence != nil, Lifetime: r.Lifetime,
		Style: r.Style, Linger: r.Linger, Faces: r.Faces, Emotes: r.Emotes,
		HeartOn: r.HeartOn, Hearts: r.Hearts,
		Opacity: op, opacitySet: opSet,
		MediaFit:  r.MediaFit,
		Thickness: r.Thickness, Spin: r.Spin, SpinSpeed: spinSpeed, spinSpeedSet: spinSpeedSet,
	}.norm()
	return nil
}

func (l Look) empty() bool {
	return l.Font == "" && l.FontSize == 0 && l.FontWeight == 0 && l.Fill == "" && l.Stroke == "" &&
		l.StrokeW == 0 && l.Shadow == "" && l.ShadowW == 0 && l.Align == "" && l.VAlign == "" && l.Fit == "" && l.Motion == "" && l.Mark == "" &&
		l.MotionOut == "" && !l.motionMSSet && l.MotionFrom == "" && l.MotionTo == "" &&
		l.Primary == "" && l.Accent == "" &&
		l.Aim == 0 && l.Spread == 0 && l.Density == 0 && l.Speed == 0 && l.Size == 0 && len(l.Colors) == 0 &&
		!l.widthSet && !l.turbSet && l.Lifetime == 0 &&
		l.Style == "" && !l.Linger && l.Faces == "" && len(l.Emotes) == 0 &&
		len(l.HeartOn) == 0 && len(l.Hearts) == 0 &&
		!l.opacitySet && l.MediaFit == "" &&
		l.Thickness == 0 && l.Spin == "" && !l.spinSpeedSet
}

func (l Look) norm() Look {
	d := defaultLook()
	if l.empty() {
		return d
	}
	if l.Font != "" {
		d.Font = strings.ToLower(l.Font)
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
	if l.Shadow != "" {
		d.Shadow = strings.ToLower(l.Shadow)
	}
	d.ShadowW = l.ShadowW
	if d.ShadowW < 0 {
		d.ShadowW = 0
	}
	if d.ShadowW > 20 {
		d.ShadowW = 20
	}
	if l.Align != "" {
		d.Align = l.Align
	}
	if l.VAlign != "" {
		d.VAlign = l.VAlign
	}
	if l.Fit != "" {
		d.Fit = l.Fit
	}
	if l.Motion != "" {
		d.Motion = strings.ToLower(l.Motion)
	}
	if l.MotionOut != "" {
		d.MotionOut = strings.ToLower(l.MotionOut)
	} else {
		d.MotionOut = d.Motion
	}
	if l.motionMSSet {
		d.MotionMS = l.MotionMS
	}
	d.motionMSSet = true
	if l.MotionFrom != "" {
		d.MotionFrom = strings.ToLower(l.MotionFrom)
	}
	if l.MotionTo != "" {
		d.MotionTo = strings.ToLower(l.MotionTo)
	}
	if l.Mark != "" {
		d.Mark = strings.ToLower(l.Mark)
	}
	if l.Primary != "" {
		d.Primary = strings.ToLower(l.Primary)
	}
	if l.Accent != "" {
		d.Accent = strings.ToLower(l.Accent)
	}
	d.Aim = l.Aim
	d.aimSet = l.aimSet
	d.Spread = l.Spread
	d.Density = l.Density
	d.Speed = l.Speed
	d.Size = l.Size
	if len(l.Colors) > 0 {
		d.Colors = append([]string(nil), l.Colors...)
	}
	d.Width = l.Width
	d.widthSet = l.widthSet
	d.Turbulence = l.Turbulence
	d.turbSet = l.turbSet
	d.Lifetime = l.Lifetime
	d.Style = strings.ToLower(strings.TrimSpace(l.Style))
	d.Linger = l.Linger
	d.Faces = strings.ToLower(strings.TrimSpace(l.Faces))
	if len(l.Emotes) > 0 {
		d.Emotes = append([]string(nil), l.Emotes...)
	}
	if len(l.HeartOn) > 0 {
		d.HeartOn = append([]string(nil), l.HeartOn...)
	}
	if len(l.Hearts) > 0 {
		d.Hearts = make([]Heart, len(l.Hearts))
		for i, h := range l.Hearts {
			d.Hearts[i] = h
			if len(h.Fills) > 0 {
				d.Hearts[i].Fills = append([]string(nil), h.Fills...)
			}
		}
	}
	d.Opacity = 100
	if l.opacitySet {
		d.Opacity = l.Opacity
		if d.Opacity < 0 {
			d.Opacity = 0
		}
		if d.Opacity > 100 {
			d.Opacity = 100
		}
		d.opacitySet = d.Opacity != 100
	}
	if l.MediaFit != "" {
		d.MediaFit = strings.ToLower(strings.TrimSpace(l.MediaFit))
	}
	d.Thickness = l.Thickness
	d.Spin = strings.ToLower(strings.TrimSpace(l.Spin))
	d.SpinSpeed = l.SpinSpeed
	d.spinSpeedSet = l.spinSpeedSet
	return d
}

// stripOpacity drops the knob on kinds that do not use it. Omitted stays fully visible.
func (l Look) stripOpacity() Look {
	l.Opacity = 100
	l.opacitySet = false
	return l
}

// stripMediaFit drops the knob on kinds that do not use it. Omitted stays contain.
func (l Look) stripMediaFit() Look {
	l.MediaFit = ""
	return l
}

// stripShadow drops the knob on kinds that are not text. Shadow w 0 is no slot shadow.
func (l Look) stripShadow() Look {
	l.Shadow = ""
	l.ShadowW = 0
	return l
}

// confettiLook fills cannon defaults. 0 on spread, density, speed, and size means unset.
// Omitted aim is 270 (12 o'clock). Aim 0 is right and is kept when the key was sent.
func confettiLook(l Look) Look {
	l = l.norm()
	l = l.stripSmoke()
	if !l.aimSet {
		l.Aim = 270
		l.aimSet = true
	}
	if l.Spread == 0 {
		l.Spread = 50
	}
	if l.Density == 0 {
		l.Density = 80
	}
	if l.Speed == 0 {
		l.Speed = 900
	}
	if l.Size == 0 {
		l.Size = 10
	}
	if len(l.Colors) == 0 {
		l.Colors = append([]string(nil), lookMarks...)
	} else {
		cols := make([]string, len(l.Colors))
		for i, c := range l.Colors {
			cols[i] = strings.ToLower(strings.TrimSpace(c))
		}
		l.Colors = cols
	}
	return l
}

func (l Look) stripConfetti() Look {
	l.Aim, l.Spread, l.Density, l.Speed, l.Size = 0, 0, 0, 0, 0
	l.aimSet = false
	l.Colors = nil
	return l.stripSmoke()
}

func (l Look) stripSmoke() Look {
	l.Width, l.Turbulence, l.Lifetime = 0, 0, 0
	l.widthSet, l.turbSet = false, false
	return l
}

func lookColorsAreMarks(cols []string) bool {
	if len(cols) != len(lookMarks) {
		return false
	}
	for i, c := range cols {
		if strings.ToLower(strings.TrimSpace(c)) != lookMarks[i] {
			return false
		}
	}
	return true
}

// smokeLook fills cloud defaults. Size 4–32 is the old streak length and becomes 1×.
// Width 0 and turbulence 0 are kept when the key was sent. The mark palette becomes gray.
func smokeLook(l Look) Look {
	l = l.norm()
	l.Aim, l.Spread, l.Speed = 0, 0, 0
	l.aimSet = false
	l = l.stripEmote().stripHearts()
	if l.Density == 0 {
		l.Density = 24
	}
	if l.Size < 25 || l.Size > 400 {
		l.Size = 100
	}
	if !l.widthSet {
		l.Width = 60
		l.widthSet = true
	}
	if l.Width < 0 {
		l.Width = 0
	}
	if l.Width > 400 {
		l.Width = 400
	}
	if !l.turbSet {
		l.Turbulence = 30
		l.turbSet = true
	}
	if l.Turbulence < 0 {
		l.Turbulence = 0
	}
	if l.Turbulence > 100 {
		l.Turbulence = 100
	}
	if l.Lifetime < 1 || l.Lifetime > 60 {
		l.Lifetime = 4
	}
	if len(l.Colors) == 0 || lookColorsAreMarks(l.Colors) {
		l.Colors = []string{"#d8d8d8"}
	} else {
		cols := make([]string, len(l.Colors))
		for i, c := range l.Colors {
			cols[i] = strings.ToLower(strings.TrimSpace(c))
		}
		l.Colors = cols
	}
	return l
}

func (l Look) stripEmote() Look {
	l.Style, l.Faces = "", ""
	l.Linger = false
	l.Emotes = nil
	return l
}

func (l Look) stripHearts() Look {
	l.HeartOn = nil
	l.Hearts = nil
	return l
}

func (l Look) stripSpin() Look {
	l.Thickness = 0
	l.Spin = ""
	l.SpinSpeed = 0
	l.spinSpeedSet = false
	return l
}

// spinLook fills block defaults. Other kinds drop these keys on save.
// spin_speed 0 is still and stays when the key was sent.
func spinLook(l Look) Look {
	l = l.norm()
	l = l.stripConfetti().stripEmote().stripHearts()
	l = l.stripSmoke()
	if l.Thickness == 0 {
		l.Thickness = 18
	}
	if l.Spin == "" {
		l.Spin = "y"
	}
	if !l.spinSpeedSet {
		l.SpinSpeed = 70
		l.spinSpeedSet = true
	}
	return l
}

func validSpin(l Look) (errKey, msg string) {
	if l.Thickness < 4 || l.Thickness > 55 {
		return "invalid_slot", "invalid look thickness"
	}
	switch l.Spin {
	case "y", "x", "tumble", "still":
	default:
		return "invalid_slot", "invalid look spin"
	}
	if l.SpinSpeed < -240 || l.SpinSpeed > 240 {
		return "invalid_slot", "invalid look spin_speed"
	}
	return "", ""
}

// heartsLook keeps the heart list and the emote-rain density, speed, and size.
// Aim, spread, palette, and emote knobs are dropped. Old heart_on names become
// cards. An empty list is one Classic heart. Unknown heart_on names stay so
// validHearts can reject them.
func heartsLook(l Look) Look {
	l = l.norm()
	l.Aim, l.Spread = 0, 0
	l.aimSet = false
	l.Colors = nil
	l = l.stripEmote().stripSmoke()
	if l.Density == 0 {
		l.Density = 16
	}
	if l.Speed == 0 {
		l.Speed = 480
	}
	if l.Size == 0 {
		l.Size = 64
	}
	known := map[string]bool{}
	var bad []string
	for _, name := range l.HeartOn {
		name = strings.ToLower(strings.TrimSpace(name))
		if name == "" {
			continue
		}
		switch name {
		case "classic", "round", "slim":
			known[name] = true
		default:
			bad = append(bad, name)
		}
	}
	hearts := make([]Heart, 0, len(l.HeartOn)+len(l.Hearts))
	for _, name := range []string{"classic", "round", "slim"} {
		if known[name] {
			hearts = append(hearts, builtinHeart(name))
		}
	}
	for _, h := range l.Hearts {
		h.Fill = strings.ToLower(strings.TrimSpace(h.Fill))
		h.Stroke = strings.ToLower(strings.TrimSpace(h.Stroke))
		if h.Stroke == "" {
			h.Stroke = "#111111"
		}
		h = normHeartFill(h)
		hearts = append(hearts, h)
	}
	if len(hearts) == 0 {
		hearts = []Heart{defaultHeart()}
	}
	l.HeartOn = bad
	if len(bad) == 0 {
		l.HeartOn = nil
	}
	l.Hearts = hearts
	return l
}

// heartsRead is heartsLook plus clamps so GET and fire stay inside 1–6 cards.
// PUT still uses heartsLook and validHearts, so a seventh heart stays 400.
func heartsRead(l Look) Look {
	l = heartsLook(l)
	l.HeartOn = nil
	if len(l.Hearts) > 6 {
		l.Hearts = append([]Heart(nil), l.Hearts[:6]...)
	}
	for i, h := range l.Hearts {
		if !hexColorRe.MatchString(h.Stroke) {
			h.Stroke = "#111111"
		}
		fills := make([]string, 0, len(h.Fills))
		for _, c := range h.Fills {
			if hexColorRe.MatchString(c) {
				fills = append(fills, c)
			}
		}
		if len(fills) > 3 {
			fills = fills[:3]
		}
		if len(fills) >= 2 {
			h.Fills = fills
			h.Fill = ""
			if !heartDirOK(h.Dir) {
				h.Dir = "up"
			}
		} else {
			h.Fills = nil
			h.Dir = ""
			if len(fills) == 1 {
				h.Fill = fills[0]
			} else if !hexColorRe.MatchString(h.Fill) {
				h.Fill = defaultHeart().Fill
			}
		}
		if h.StrokeW < 0 {
			h.StrokeW = 0
		}
		if h.StrokeW > 20 {
			h.StrokeW = 20
		}
		l.Hearts[i] = h
	}
	if l.Density < 1 || l.Density > 400 {
		l.Density = 16
	}
	if l.Speed < 100 || l.Speed > 3000 {
		l.Speed = 480
	}
	if l.Size < 24 || l.Size > 256 {
		l.Size = 64
	}
	return l
}

func heartDirOK(s string) bool {
	switch s {
	case "up", "down", "left", "right":
		return true
	}
	return false
}

// normHeartFill keeps a solid fill, or 2–3 gradient stops. One stop in fills
// becomes fill. Dir is kept only for a gradient; omitted is up.
func normHeartFill(h Heart) Heart {
	fills := make([]string, 0, len(h.Fills))
	for _, c := range h.Fills {
		c = strings.ToLower(strings.TrimSpace(c))
		if c == "" {
			continue
		}
		fills = append(fills, c)
	}
	if len(fills) == 1 && h.Fill == "" {
		h.Fill = fills[0]
		fills = nil
	}
	if len(fills) >= 2 {
		h.Fills = fills
		h.Fill = ""
		h.Dir = strings.ToLower(strings.TrimSpace(h.Dir))
		if h.Dir == "" {
			h.Dir = "up"
		}
		return h
	}
	h.Fills = nil
	h.Dir = ""
	return h
}

// emoteLook fills rain defaults. 0 on spread, density, speed, and size means unset.
// faces all drops the code list. Colors are the cannon palette and do not apply.
func emoteLook(l Look) Look {
	l = l.norm()
	if l.Style == "" {
		l.Style = "rain"
	}
	if l.Faces == "" {
		l.Faces = "all"
	}
	if l.Faces == "all" {
		l.Emotes = nil
	}
	if !l.aimSet {
		l.Aim = 270
		l.aimSet = true
	}
	if l.Spread == 0 {
		l.Spread = 50
	}
	if l.Density == 0 {
		l.Density = 16
	}
	if l.Speed == 0 {
		l.Speed = 480
	}
	if l.Size == 0 {
		l.Size = 64
	}
	l.Colors = nil
	return l.stripSmoke()
}

// Aim 0 is a real direction, so omitempty would turn "point right" into "unset".
// Include aim only once this look is a cannon and the key was set.
func (l Look) MarshalJSON() ([]byte, error) {
	type lookJSON struct {
		Font       string   `json:"font"`
		FontSize   int      `json:"font_size"`
		FontWeight int      `json:"font_weight"`
		Fill       string   `json:"fill"`
		Stroke     string   `json:"stroke"`
		StrokeW    int      `json:"stroke_w"`
		Shadow     string   `json:"shadow,omitempty"`
		ShadowW    int      `json:"shadow_w,omitempty"`
		Align      string   `json:"align"`
		VAlign     string   `json:"v_align"`
		Fit        string   `json:"fit"`
		Motion     string   `json:"motion"`
		MotionOut  string   `json:"motion_out"`
		MotionMS   int      `json:"motion_ms"`
		MotionFrom string   `json:"motion_from"`
		MotionTo   string   `json:"motion_to"`
		Mark       string   `json:"mark,omitempty"`
		Primary    string   `json:"primary,omitempty"`
		Accent     string   `json:"accent,omitempty"`
		Aim        *int     `json:"aim,omitempty"`
		Spread     int      `json:"spread,omitempty"`
		Density    int      `json:"density,omitempty"`
		Speed      int      `json:"speed,omitempty"`
		Size       int      `json:"size,omitempty"`
		Colors     []string `json:"colors,omitempty"`
		Width      *int     `json:"width,omitempty"`
		Turbulence *int     `json:"turbulence,omitempty"`
		Lifetime   int      `json:"lifetime,omitempty"`
		Style      string   `json:"style,omitempty"`
		Linger     bool     `json:"linger,omitempty"`
		Faces      string   `json:"faces,omitempty"`
		Emotes     []string `json:"emotes,omitempty"`
		HeartOn    []string `json:"heart_on,omitempty"`
		Hearts     []Heart  `json:"hearts,omitempty"`
		Opacity    *int     `json:"opacity,omitempty"`
		MediaFit   string   `json:"media_fit,omitempty"`
		Thickness  int      `json:"thickness,omitempty"`
		Spin       string   `json:"spin,omitempty"`
		SpinSpeed  *int     `json:"spin_speed,omitempty"`
	}
	o := lookJSON{
		Font: l.Font, FontSize: l.FontSize, FontWeight: l.FontWeight,
		Fill: l.Fill, Stroke: l.Stroke, StrokeW: l.StrokeW,
		Align: l.Align, VAlign: l.VAlign, Fit: l.Fit, Motion: l.Motion,
		MotionOut: l.MotionOut, MotionMS: l.MotionMS, MotionFrom: l.MotionFrom, MotionTo: l.MotionTo,
		Mark: l.Mark, Primary: l.Primary, Accent: l.Accent,
		Spread: l.Spread, Density: l.Density, Speed: l.Speed, Size: l.Size, Colors: l.Colors,
		Style: l.Style, Linger: l.Linger, Faces: l.Faces, Emotes: l.Emotes,
		HeartOn: l.HeartOn, Hearts: l.Hearts,
	}
	if l.aimSet {
		a := l.Aim
		o.Aim = &a
	}
	if l.widthSet {
		w := l.Width
		o.Width = &w
	}
	if l.turbSet {
		t := l.Turbulence
		o.Turbulence = &t
	}
	o.Lifetime = l.Lifetime
	if l.opacitySet {
		op := l.Opacity
		o.Opacity = &op
	}
	if l.MediaFit == "cover" {
		o.MediaFit = "cover"
	}
	if l.ShadowW > 0 {
		o.Shadow = l.Shadow
		o.ShadowW = l.ShadowW
	}
	o.Thickness = l.Thickness
	o.Spin = l.Spin
	if l.spinSpeedSet {
		sp := l.SpinSpeed
		o.SpinSpeed = &sp
	}
	return json.Marshal(o)
}

func validConfetti(l Look) (errKey, msg string) {
	if l.Aim < 0 || l.Aim > 359 {
		return "invalid_slot", "invalid look aim"
	}
	if l.Spread < 1 || l.Spread > 180 {
		return "invalid_slot", "invalid look spread"
	}
	if l.Density < 1 || l.Density > 400 {
		return "invalid_slot", "invalid look density"
	}
	if l.Speed < 100 || l.Speed > 3000 {
		return "invalid_slot", "invalid look speed"
	}
	if l.Size < 4 || l.Size > 32 {
		return "invalid_slot", "invalid look size"
	}
	if len(l.Colors) < 1 || len(l.Colors) > 8 {
		return "invalid_slot", "invalid look color"
	}
	for _, c := range l.Colors {
		if !hexColorRe.MatchString(c) {
			return "invalid_slot", "invalid look color"
		}
	}
	return "", ""
}

func validSmoke(l Look) (errKey, msg string) {
	if l.Density < 1 || l.Density > 400 {
		return "invalid_slot", "invalid look density"
	}
	if l.Size < 25 || l.Size > 400 {
		return "invalid_slot", "invalid look size"
	}
	if l.Width < 0 || l.Width > 400 {
		return "invalid_slot", "invalid look width"
	}
	if l.Turbulence < 0 || l.Turbulence > 100 {
		return "invalid_slot", "invalid look turbulence"
	}
	if l.Lifetime < 1 || l.Lifetime > 60 {
		return "invalid_slot", "invalid look lifetime"
	}
	if len(l.Colors) < 1 || len(l.Colors) > 8 {
		return "invalid_slot", "invalid look color"
	}
	for _, c := range l.Colors {
		if !hexColorRe.MatchString(c) {
			return "invalid_slot", "invalid look color"
		}
	}
	return "", ""
}

var emoteRefRe = regexp.MustCompile(`^(channel|global)/[A-Za-z0-9_]{1,50}$`)

func validEmote(l Look) (errKey, msg string) {
	switch l.Style {
	case "rain", "burst":
	default:
		return "invalid_slot", "invalid look style"
	}
	switch l.Faces {
	case "one", "these", "all":
	default:
		return "invalid_slot", "invalid look faces"
	}
	if l.Faces == "one" && len(l.Emotes) > 1 {
		return "invalid_slot", "invalid look emotes"
	}
	if l.Faces != "all" {
		for _, ref := range l.Emotes {
			if !emoteRefRe.MatchString(ref) {
				return "invalid_slot", "invalid look emotes"
			}
		}
	}
	if l.Aim < 0 || l.Aim > 359 {
		return "invalid_slot", "invalid look aim"
	}
	if l.Spread < 1 || l.Spread > 180 {
		return "invalid_slot", "invalid look spread"
	}
	if l.Density < 1 || l.Density > 400 {
		return "invalid_slot", "invalid look density"
	}
	if l.Speed < 100 || l.Speed > 3000 {
		return "invalid_slot", "invalid look speed"
	}
	if l.Size < 24 || l.Size > 256 {
		return "invalid_slot", "invalid look size"
	}
	return "", ""
}

func validHearts(l Look) (errKey, msg string) {
	if len(l.Hearts) < 1 || len(l.Hearts) > 6 {
		return "invalid_slot", "invalid look heart"
	}
	if len(l.HeartOn) > 0 {
		return "invalid_slot", "invalid look heart"
	}
	for _, h := range l.Hearts {
		if !hexColorRe.MatchString(h.Stroke) {
			return "invalid_slot", "invalid look heart"
		}
		if len(h.Fills) == 0 {
			if !hexColorRe.MatchString(h.Fill) || h.Dir != "" {
				return "invalid_slot", "invalid look heart"
			}
		} else if len(h.Fills) < 2 || len(h.Fills) > 3 || h.Fill != "" || !heartDirOK(h.Dir) {
			return "invalid_slot", "invalid look heart"
		} else {
			for _, c := range h.Fills {
				if !hexColorRe.MatchString(c) {
					return "invalid_slot", "invalid look heart"
				}
			}
		}
		if h.StrokeW < 0 || h.StrokeW > 20 {
			return "invalid_slot", "invalid look heart"
		}
	}
	if l.Density < 1 || l.Density > 400 {
		return "invalid_slot", "invalid look density"
	}
	if l.Speed < 100 || l.Speed > 3000 {
		return "invalid_slot", "invalid look speed"
	}
	if l.Size < 24 || l.Size > 256 {
		return "invalid_slot", "invalid look size"
	}
	return "", ""
}

func validLook(l Look) (errKey, msg string) {
	l = l.norm()
	if !hexColorRe.MatchString(l.Fill) || !hexColorRe.MatchString(l.Stroke) ||
		(l.Shadow != "" && !hexColorRe.MatchString(l.Shadow)) ||
		(l.Primary != "" && !hexColorRe.MatchString(l.Primary)) ||
		(l.Accent != "" && !hexColorRe.MatchString(l.Accent)) {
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
	switch l.VAlign {
	case "top", "middle", "bottom":
	default:
		return "invalid_slot", "invalid look v_align"
	}
	okFont := false
	for _, f := range lookFonts {
		if l.Font == f {
			okFont = true
			break
		}
	}
	if !okFont {
		return "invalid_slot", "invalid look font"
	}
	switch l.Fit {
	case "shrink", "wrap", "ellipsis", "ticker":
	default:
		return "invalid_slot", "invalid look fit"
	}
	switch l.MediaFit {
	case "", "contain", "cover":
	default:
		return "invalid_slot", "invalid look media_fit"
	}
	switch l.Motion {
	case "fade", "slide", "scale", "pop":
	default:
		return "invalid_slot", "invalid look motion"
	}
	switch l.MotionOut {
	case "fade", "slide", "scale", "pop":
	default:
		return "invalid_slot", "invalid look motion"
	}
	if l.MotionMS < 0 || l.MotionMS > 2000 {
		return "invalid_slot", "invalid look motion"
	}
	switch l.MotionFrom {
	case "top", "bottom", "left", "right":
	default:
		return "invalid_slot", "invalid look motion"
	}
	switch l.MotionTo {
	case "top", "bottom", "left", "right":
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
