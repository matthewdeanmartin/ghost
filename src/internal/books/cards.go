package books

import (
	"fmt"
	"strconv"
	"strings"
)

// Card is part of the prompt. A literal label survives Markdown rendering.
func Card(number int, b Book) string {
	return fmt.Sprintf("Book %d · %s — %s (%s)\n   %s\n", number, b.Title, b.Author, b.Source, b.Detail)
}

// CardLabels reads only the two header formats written by the bookshelf job.
// Preserve the entire title and credit; an em dash can also occur in a title.
func CardLabels(task string) map[int]string {
	labels := map[int]string{}
	for _, line := range strings.Split(task, "\n") {
		rest, modern := strings.CutPrefix(line, "Book ")
		separator := ". "
		if modern {
			separator = " · "
		}
		num, header, ok := strings.Cut(rest, separator)
		n, err := strconv.Atoi(num)
		if !ok || err != nil || n < 1 || n > 8 {
			continue
		}
		source := strings.LastIndex(header, " (")
		if source > 0 && strings.HasSuffix(header, ")") {
			labels[n] = header[:source]
		}
	}
	return labels
}

type ChoiceError string

func (e ChoiceError) RefusalKind() string { return string(e) }
func (e ChoiceError) Error() string {
	switch e {
	case "book_format":
		return "Each pick needs a card number, a vertical bar and a reading reason."
	case "book_number":
		return "The reply selected a card outside this shortlist."
	case "book_duplicate":
		return "The same card was selected twice."
	case "book_limit":
		return "The reply selected more than three books."
	case "book_reason_length":
		return "A reading reason must be 8 to 220 characters."
	case "book_reason_text":
		return "A reading reason contained a link, reserved punctuation or a control character."
	}
	return ""
}
