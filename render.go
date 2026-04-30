package main

import (
	"charm.land/glamour/v2"
	"charm.land/glamour/v2/ansi"
)

func getRenderer(width int) *glamour.TermRenderer {
	r, err := glamour.NewTermRenderer(
		glamour.WithStyles(tokyoNightStyles()),
		glamour.WithWordWrap(width-10),
	)
	if err != nil {
		return nil
	}
	return r
}

func renderMarkdown(text string, width int) string {
	r := getRenderer(width)
	if r == nil {
		return text
	}
	out, err := r.Render(text)
	if err != nil {
		return text
	}
	return out
}

func tokyoNightStyles() ansi.StyleConfig {
	bold := true

	return ansi.StyleConfig{
		Document: ansi.StyleBlock{
			StylePrimitive: ansi.StylePrimitive{
				Color: ptrColor(colorWhite),
			},
		},
		Heading: ansi.StyleBlock{
			StylePrimitive: ansi.StylePrimitive{
				Color: ptrColor(colorBlue),
				Bold:  &bold,
			},
		},
		H1: ansi.StyleBlock{
			StylePrimitive: ansi.StylePrimitive{
				Color: ptrColor(colorBlue),
				Bold:  &bold,
			},
		},
		H2: ansi.StyleBlock{
			StylePrimitive: ansi.StylePrimitive{
				Color: ptrColor(colorBlue),
				Bold:  &bold,
			},
		},
		H3: ansi.StyleBlock{
			StylePrimitive: ansi.StylePrimitive{
				Color: ptrColor(colorBlue),
				Bold:  &bold,
			},
		},
		Text: ansi.StylePrimitive{
			Color: ptrColor(colorWhite),
		},
		Strikethrough: ansi.StylePrimitive{
			CrossedOut: &bold,
		},
		Emph: ansi.StylePrimitive{
			Italic: &bold,
		},
		Strong: ansi.StylePrimitive{
			Bold: &bold,
		},
		Code: ansi.StyleBlock{
			StylePrimitive: ansi.StylePrimitive{
				Color:           ptrColor(colorCyan),
				BackgroundColor: ptrColor(colorComment),
			},
		},
		CodeBlock: ansi.StyleCodeBlock{
			StyleBlock: ansi.StyleBlock{
				StylePrimitive: ansi.StylePrimitive{
					Color: ptrColor(colorWhite),
				},
			},
			Chroma: &ansi.Chroma{
				Text:          ansi.StylePrimitive{Color: ptrColor(colorWhite)},
				Comment:       ansi.StylePrimitive{Color: ptrColor(colorComment), Italic: &bold},
				Keyword:       ansi.StylePrimitive{Color: ptrColor(colorPurple)},
				Name:          ansi.StylePrimitive{Color: ptrColor(colorWhite)},
				Literal:       ansi.StylePrimitive{Color: ptrColor(colorCyan)},
				LiteralString: ansi.StylePrimitive{Color: ptrColor(colorGreen)},
				Operator:      ansi.StylePrimitive{Color: ptrColor(colorBlue)},
			},
		},
		Link: ansi.StylePrimitive{
			Color:     ptrColor(colorBlue),
			Underline: &bold,
		},
		LinkText: ansi.StylePrimitive{
			Color: ptrColor(colorBlue),
		},
		Item: ansi.StylePrimitive{
			Color: ptrColor(colorWhite),
		},
		Enumeration: ansi.StylePrimitive{
			Color: ptrColor(colorWhite),
		},
		BlockQuote: ansi.StyleBlock{
			StylePrimitive: ansi.StylePrimitive{
				Color: ptrColor(colorComment),
			},
			Indent: func() *uint { u := uint(2); return &u }(),
		},
		HorizontalRule: ansi.StylePrimitive{
			Color: ptrColor(colorComment),
		},
		List: ansi.StyleList{
			StyleBlock: ansi.StyleBlock{
				StylePrimitive: ansi.StylePrimitive{
					Color: ptrColor(colorWhite),
				},
			},
		},
		Paragraph: ansi.StyleBlock{
			StylePrimitive: ansi.StylePrimitive{
				Color: ptrColor(colorWhite),
			},
		},
	}
}

func ptrColor(c string) *string { return &c }
