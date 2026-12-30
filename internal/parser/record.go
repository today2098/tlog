package parser

type attr struct {
	key   string
	value string
	group []*attr // nil if the attribute is not a group
}

type record struct {
	time    string
	source  string
	level   string
	message string
	attrs   []*attr
}
