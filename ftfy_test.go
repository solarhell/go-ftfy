package ftfy

import "testing"

func TestIsMojibakeHighPrecision(t *testing.T) {
	badSamples := []string{
		"The cafÃ© is open",
		"Itâ€™s late",
		"âœ” No problems",
		"ÐšÐ¾Ð¼Ð¸Ñ‚ÐµÑ‚",
		"Ã¡Ã©Ã\u00adÃ³Ãº",
		"â”œâ”€",
		"ðŸ‘€",
		"äºº",
		"Ã\u00a0",
		"æ\ufffdŽè€\ufffdå¸ˆä¸\ufffdæ˜¯ä½ è€\ufffdå¸ˆ",
		"11æœˆ10æ—¥ï¼Œä¸€ä½\ufffdæ™ºç•Œ V9 è½¦ä¸»å\ufffd‘æ–",
		"ðŸ‡ºðŸ‡¸ðŸ\ufffd¶ðŸ\ufffd’ ðŸŽ¶",
		"ä¸\ufffd",
		string([]byte{0xFF, 0xFE}), // invalid UTF-8
	}
	for _, s := range badSamples {
		if !IsMojibake(s) {
			t.Errorf("IsMojibake(%q) = false (badness=%d), want true", s, Badness(s))
		}
	}

	goodSamples := []string{
		"Hello, world!",
		"She said it’s “encouraging” — really… • ok",
		"À la fin de la journée, « très » 50 €. naïve, Ça",
		"Комитет собрался во вторник. ВГРС Ёё «Привет»",
		"委员会周二开会，“令人鼓舞”。",
		"Αθήνα ° © ® ½ ¿Qué? ¡Sí! Straße",
		"“FETÖ”",
		"Sévaré–Konna",
		"Santos（绰号“Pará”）与“José”同日遇袭",
		"她说“perché”然后走了",
		"She said “perché”… and “café”…",
		"Working with @Etched, our models built a Kimi-K3 MLA kernel 🚀",
	}
	for _, s := range goodSamples {
		if IsMojibake(s) {
			t.Errorf("IsMojibake(%q) = true (badness=%d, fixed=%q), want false", s, Badness(s), FixEncoding(s))
		}
	}
}

func TestFixEncoding(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"cp1252 checkmark", "âœ” No problems", "✔ No problems"},
		{"cp1252 curly apostrophe", "Itâ€™s late", "It’s late"},
		{"cp1252 emoji", "Look ðŸ‘€ here", "Look 👀 here"},
		{"cp1252 cjk", "ä½\u00a0å¥½ä¸–ç•Œ", "你好世界"},
		{"double encoded", "Ã¢â‚¬â„¢", "’"},
		{"russian win1252", "ÐšÐ¾Ð¼Ð¸Ñ‚ÐµÑ‚", "Комитет"},
		{"nbsp turned space", "Ã  la fin", "à la fin"},
		{"latin1 c1 control", "Hello\u0093world\u0094", "Hello“world”"},
		{"clean text unchanged", "委员会周二开会，“令人鼓舞”。", "委员会周二开会，“令人鼓舞”。"},
		{"clean mixed cjk+latin unchanged", "Santos（绰号“Pará”）与“José”同日遇袭", "Santos（绰号“Pará”）与“José”同日遇袭"},
		{"clean european unchanged", "Sévaré–Konna & “FETÖ”", "Sévaré–Konna & “FETÖ”"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, steps := FixEncodingAndExplain(tc.in)
			if got != tc.want {
				t.Errorf("FixEncoding(%q) = %q (steps=%+v), want %q", tc.in, got, steps, tc.want)
			}
		})
	}
}

func TestFixTextPipeline(t *testing.T) {
	in := "\x1b[36;44mBroken text&hellip; it&#x2019;s ﬂubberiﬁc!\x1b[0m\r\n"
	want := "Broken text… it's flubberific!\n"
	if got := FixText(in); got != want {
		t.Errorf("FixText() = %q, want %q", got, want)
	}
}

func BenchmarkIsMojibakeCleanASCII(b *testing.B) {
	s := "Working with @Etched, our models built a Kimi-K3 MLA kernel from scratch and optimized it to 97%."
	for b.Loop() {
		_ = IsMojibake(s)
	}
}

func BenchmarkIsMojibakeCleanCJK(b *testing.B) {
	s := "委员会周二开会，“令人鼓舞”，并且讨论了多项重要议题与后续计划。"
	for b.Loop() {
		_ = IsMojibake(s)
	}
}

func BenchmarkFixEncodingMojibake(b *testing.B) {
	s := "Itâ€™s late and âœ” No problems ðŸ‘€"
	for b.Loop() {
		_ = FixEncoding(s)
	}
}
