package episode

import (
	"slices"
	"strings"
)

// extra is what the name says it is in place of an episode. An opening of a special is an
// opening.
func (r *reading) extra() Extra {
	var found Extra
	for k := range r.toks {
		kind := extraWord(r.toks, k)
		if kind == 0 || r.joined(k) || !r.isNoTitle(k) {
			continue
		}
		if kind == ExtraTheme {
			return kind
		}
		if found == 0 {
			found = kind
		}
	}
	return found
}

// isNoTitle reports whether token k, which names an extra, is none of a title's words. One
// that a title can hold too counts behind the season, or where a number, a bracket or the end
// follows it; behind a mark such as S01E05 it is the episode's title. OP, ED and PV with
// their number glued to them count anywhere in a name that states no episode.
func (r *reading) isNoTitle(k int) bool {
	if ownsNoTitle(r.toks, k) || numbersItself(r.toks[k].text) && !r.statesEpisode() {
		return true
	}
	return len(r.shapes) == 0 && !r.inTitle(k) && (r.behindSeason(k) || standsLast(r.toks, k))
}

// statesEpisode reports whether the name numbers an episode by more than a spaced number,
// which can be the title's.
func (r *reading) statesEpisode() bool {
	return len(r.shapes) > 0 || slices.ContainsFunc(r.runs, func(u run) bool { return u.form != bySpace })
}

// inTitle reports whether token k stands behind an episode's number with a word
// between them, in the episode's title ("- 07 - Pool Opening", "07. Pool Opening").
func (r *reading) inTitle(k int) bool {
	if k == 0 {
		return false
	}
	if before := r.toks[k-1].text; isDigit(before[len(before)-1]) {
		return false
	}
	first := r.toks[0]
	if _, ok := leading(first.text); ok && (first.after == " - " || first.after == ". ") {
		return true
	}
	return slices.ContainsFunc(r.runs, func(u run) bool {
		return u.form != bySpace && !u.extra && u.mark.From < r.toks[k].at
	})
}

// joined reports whether token k is one more thing in a release ("S01 + OVA").
func (r *reading) joined(k int) bool {
	if strings.ContainsAny(r.toks[k].before, "+&") {
		return true
	}
	return k > 0 && (strings.EqualFold(r.toks[k-1].text, "with") || strings.EqualFold(r.toks[k-1].text, "and"))
}

func (r *reading) behindSeason(k int) bool {
	return len(r.stated) > 0 && r.stated[0].mark.To <= r.toks[k].at
}

// standsLast reports whether a number, a bracket or nothing follows token k.
func standsLast(toks []token, k int) bool {
	if k+1 == len(toks) || strings.ContainsAny(toks[k].after, "[(])") {
		return true
	}
	_, ok := number(toks[k+1].text)
	return ok
}

// numbersItself reports whether text is OP, ED or PV with its number glued to it. CM and MV
// are left out, since "CM8" is a release group and "MV22" an aircraft, and so is "ED2K".
func numbersItself(text string) bool {
	word := cutNumber(text)
	return word != text && isDigit(text[len(text)-1]) && (word == "OP" || word == "ED" || word == "PV")
}

// ownsNoTitle reports whether token k is a word that no title holds.
func ownsNoTitle(toks []token, k int) bool {
	word := cutNumber(toks[k].text)
	switch strings.ToUpper(word) {
	case "NCOP", "NCED", "OVA", "OAD", "CREDITLESS", "TEXTLESS":
		return true
	}
	if word == "SP" && word != toks[k].text {
		return true // "SP06"
	}
	return isThemeWord(word) && k > 0 && (strings.EqualFold(toks[k-1].text, "clean") || toks[k-1].text == "NC")
}

// extraWord is the kind that token k names, a number glued to it left out ("ED01",
// "OVA2").
func extraWord(toks []token, k int) Extra {
	t := toks[k]
	if t.inside && crc(t.text) || isGroup(toks, k) {
		return 0
	}
	word := cutNumber(t.text)
	if isThemeWord(word) {
		return ExtraTheme
	}
	kind := shortExtras[word]
	if kind == 0 {
		kind = extraWords[strings.ToLower(word)]
	}
	switch {
	case strings.EqualFold(word, "music") && !nextIs(toks, k, "video"):
		return 0
	case strings.EqualFold(word, "special") && (nextIs(toks, k, "edition") || k == 0 || toks[k-1].inside && !t.inside):
		return 0 // as the first word it is the title's ("Special 7 - 12")
	}
	return kind
}

// isGroup reports whether token k is a name's release group that reads like a commercial or a
// music video with its number ("x264-CM8", "x264-CM8[site]").
func isGroup(toks []token, k int) bool {
	word := cutNumber(toks[k].text)
	return (k+1 == len(toks) || toks[k].after == "[") && toks[k].before == "-" && word != toks[k].text && (word == "CM" || word == "MV")
}

func nextIs(toks []token, k int, word string) bool {
	return k+1 < len(toks) && strings.EqualFold(toks[k+1].text, word)
}

// shortExtras count in capitals alone, extraWords in any case.
var (
	shortExtras = map[string]Extra{"SP": ExtraSpecial, "PV": ExtraClip, "CM": ExtraClip, "MV": ExtraClip}
	extraWords  = map[string]Extra{
		"creditless": ExtraTheme, "textless": ExtraTheme,
		"ova": ExtraSpecial, "ovas": ExtraSpecial, "oad": ExtraSpecial, "oads": ExtraSpecial,
		"special": ExtraSpecial, "specials": ExtraSpecial, "extras": ExtraSpecial, "bonus": ExtraSpecial, "bloopers": ExtraSpecial,
		"menu": ExtraClip, "menus": ExtraClip, "trailer": ExtraClip, "teaser": ExtraClip, "preview": ExtraClip, "music": ExtraClip,
	}
)

func isThemeWord(word string) bool {
	switch strings.ToLower(word) {
	case "ncop", "nced", "opening", "ending":
		return true
	}
	return word == "OP" || word == "ED"
}

// cutNumber is a word without the number glued to it, also one with a letter or a
// version behind it: "ED1b" is ED, and the checksum "ED142E86" stays whole.
func cutNumber(s string) string {
	i := 0
	for i < len(s) && isLetter(s[i]) {
		i++
	}
	if end := digitEnd(s, i); end > i && (len(s)-end <= 1 || version(s[end:])) {
		return s[:i]
	}
	return s
}

// ordinal is the number of a word before "Season" ("2nd", "Second"); "Final" is one
// without a number.
func ordinal(s string) (digits string, ok bool) {
	lower := strings.ToLower(s)
	for i, word := range []string{"final", "first", "second", "third", "fourth", "fifth"} {
		if lower == word {
			return "012345"[i : i+1][:min(i, 1)], true
		}
	}
	if end := digitEnd(lower, 0); end > 0 {
		switch lower[end:] {
		case "st", "nd", "rd", "th":
			return lower[:end], true
		}
	}
	return "", false
}
