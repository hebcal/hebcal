package omer

// AnaBekoachWord returns the word of the Ana BeKoach prayer that
// corresponds to this day of the Omer: one of the 42 words of its seven
// verses, with the seventh day of each week giving that verse's acrostic
// abbreviation. Day 1 is "אָנָּא"; day 7 is "אב״ג ית״ץ".
func (ev OmerEvent) AnaBekoachWord() string {
	return anaBekoachWords[ev.OmerDay-1]
}

// LamnatzeachWord returns the word of Psalm 67 (Lamnatzeach) that
// corresponds to this day of the Omer: the 49 words of verses 2-8, in order.
// Day 1 is "אֱלֹהִים"; day 49 is "אָרֶץ".
func (ev OmerEvent) LamnatzeachWord() string {
	return lamnatzeachWords[ev.OmerDay-1]
}

// LamnatzeachLetter returns the letter of Psalm 67:5, which has 49 letters,
// that corresponds to this day of the Omer. Day 1 is "י"; day 49 is "ה".
func (ev OmerEvent) LamnatzeachLetter() string {
	return lamnatzeachLetters[ev.OmerDay-1]
}
