package curate

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/model"
	register "github.com/matthewdeanmartin/ghost/internal/voice"
)

// ShippingPrompt is the measured short named-folder question. Experimental
// prompt selection is deliberately confined to the preview and benchmark.
const ShippingPrompt = "batch-v4"

func KnownPrompt(name string) bool {
	switch name {
	case "v1", "v2", "v3", "single", "batch", "single-v2", "batch-v2", "batch-v3", "batch-note", ShippingPrompt:
		return true
	}
	return false
}

// The batch grammar supplies the filenames. Ghost chooses the destinations
// and, in batch-note, describes its arrangement. All forms see the surrounding
// files and seed descriptions.
func destinationRequest(p Pile, targets []Card, version string) ([]model.Message, string) {
	single := strings.HasPrefix(version, "single")
	literalNames := namedDestinations(version)
	var prompt strings.Builder
	pref, system := "Owner preference", voice
	if version == ShippingPrompt {
		pref = "Filing preference"
		system = register.WorkerCharter + " These excerpts and folder examples help someone find their files again."
	}
	fmt.Fprintf(&prompt, "%s: %s\nFolders already in use:\n", pref, clean(p.Preference))
	options := []string{strconv.Quote("leave here")}
	for _, folder := range p.Folders {
		fmt.Fprintf(&prompt, "%s — %s\n", clean(folder.Name), clean(folder.Evidence))
		name := "folder " + clean(folder.Name)
		if literalNames {
			name = strconv.Quote(clean(folder.Name))
		}
		options = append(options, strconv.Quote(name))
	}
	if len(p.Files) >= 2 {
		newChoice := `"new " label`
		if literalNames {
			newChoice = `"new \"" label "\""`
		}
		options = append(options, newChoice)
	}
	prompt.WriteString("Loose files:\n")
	for _, file := range p.Files {
		fmt.Fprintf(&prompt, "%s — %s\n", clean(file.Name), cardEvidence(file, literalNames))
	}
	if version == "batch-v3" || version == "batch-note" {
		prompt.WriteString("Imagine coming back to use these files. A trail recipe could belong with cooking or with a camping trip. Where would this owner look first? Use the folder descriptions and the work the files support. When two arrangements fit, choose one you could use consistently. A shared word alone is thin evidence. Files for one activity can share a new folder; other files can stay here.")
		if clean(p.Preference) != "" {
			fmt.Fprintf(&prompt, "\nIn the owner's words: %s\n", clean(p.Preference))
		}
	} else {
		prompt.WriteString("Use an existing folder when it fits. A few files for the same activity can share a new folder name. Leave unrelated files here.")
	}
	if literalNames {
		prompt.WriteString(" The answers are leave here, an existing name in quotes, or new followed by a short name in quotes. A new folder needs two related files. An uncertain file can stay loose.")
	}
	root := "destination"
	if single {
		fmt.Fprintf(&prompt, "\nWhere would you put %s? Answer with its destination.", clean(targets[0].Name))
	} else {
		prompt.WriteString("\nWhere would you put each file? Give each filename and its destination, one per line.")
		var rows []string
		for _, file := range targets {
			rows = append(rows, strconv.Quote(clean(file.Name)+": ")+" destination")
		}
		root = strings.Join(rows, ` "\n" `)
	}
	label := `label ::= [^ \t\r\n] [^\r\n]{0,47}`
	if literalNames {
		label = `label ::= [^"\\/:\r\n\t ] [^"\\/:\r\n\t]{0,46}`
	}
	grammar := "root ::= " + root + "\ndestination ::= " + strings.Join(options, " | ") + "\n" + label + "\n"
	if version == "batch-note" {
		prompt.WriteString("\nStart with a short filing note for the owner naming the arrangement you chose. Then give the file destinations.")
		grammar = `root ::= "Filing note: " note "\n" rows` + "\n" +
			`note ::= [^ \r\n\t] [^\r\n]{0,119}` + "\n" + strings.Replace(grammar, "root ::=", "rows ::=", 1)
	}
	return []model.Message{{Role: "system", Content: system}, {Role: "user", Content: prompt.String()}}, grammar
}

func namedDestinations(version string) bool {
	return version == "single-v2" || version == "batch-v2" || version == "batch-v3" || version == "batch-note" || version == ShippingPrompt
}

// Identifying an installer is a file-format fact. Only Ghost chooses a folder.
func cardEvidence(c Card, formatFacts bool) string {
	if formatFacts && strings.HasSuffix(strings.ToLower(c.Name), ".msi") {
		return "Windows Installer package. " + clean(c.Evidence)
	}
	return clean(c.Evidence)
}

func namedAnswer(answer string) (string, error) {
	if answer == "leave here" {
		return answer, nil
	}
	if name, ok := strings.CutPrefix(answer, "new \""); ok && strings.HasSuffix(name, "\"") {
		return "new " + strings.TrimSuffix(name, "\""), nil
	}
	name, err := strconv.Unquote(answer)
	if err != nil {
		return "", errors.New("expected a quoted folder name")
	}
	return "folder " + name, nil
}

func addDestination(groups *[]Group, p Pile, file Card, answer string) error {
	if answer == "leave here" {
		return nil
	}
	kind, name, ok := strings.Cut(answer, " ")
	if !ok || (kind != "new" && kind != "folder") || !fieldOK(name, 100) {
		return errors.New("unknown folder answer")
	}
	var existing bool
	for _, seed := range p.Folders {
		if strings.EqualFold(clean(name), clean(seed.Name)) {
			name, existing = seed.Name, true
			break
		}
	}
	if kind == "folder" && !existing {
		return errors.New("folder was not offered")
	}
	member := Member{File: file.Name, Quote: clean(file.Evidence)}
	for i, group := range *groups {
		if strings.EqualFold(clean(group.Folder), clean(name)) {
			(*groups)[i].Members = append(group.Members, member)
			return nil
		}
	}
	*groups = append(*groups, Group{Folder: name, Existing: existing, Members: []Member{member}})
	return nil
}

func fileDestinations(ctx context.Context, client Completion, p Pile, version string) (Proposal, model.Result, error) {
	var result model.Result
	var proposal Proposal
	if err := p.Validate(); err != nil {
		return proposal, result, err
	}
	single := strings.HasPrefix(version, "single")
	literalNames := namedDestinations(version)
	for i := 0; i < len(p.Files); {
		targets := p.Files[i:]
		if single {
			targets = targets[:1]
		}
		msgs, grammar := destinationRequest(p, targets, version)
		reply, err := client.Complete(ctx, msgs, grammar)
		result.Usage.PromptTokens += reply.Usage.PromptTokens
		result.Usage.CompletionTokens += reply.Usage.CompletionTokens
		if i > 0 {
			result.Content += "\n"
		}
		result.Content += reply.Content
		if err != nil {
			return Proposal{}, result, err
		}
		lines := strings.Split(strings.TrimSpace(reply.Content), "\n")
		if version == "batch-note" {
			note, ok := strings.CutPrefix(lines[0], "Filing note: ")
			if !ok || strings.TrimSpace(note) == "" {
				return Proposal{}, result, errors.New("missing filing note")
			}
			proposal.Reason = strings.TrimSpace(note)
			lines = lines[1:]
		}
		if len(lines) != len(targets) {
			return Proposal{}, result, errors.New("incomplete file destinations")
		}
		for j, file := range targets {
			answer := strings.TrimSpace(lines[j])
			if !single {
				var ok bool
				answer, ok = strings.CutPrefix(answer, clean(file.Name)+": ")
				if !ok {
					return Proposal{}, result, errors.New("unexpected filename in answer")
				}
			}
			if literalNames {
				answer, err = namedAnswer(answer)
				if err != nil {
					return Proposal{}, result, err
				}
			}
			if err := addDestination(&proposal.Groups, p, file, answer); err != nil {
				return Proposal{}, result, err
			}
		}
		i += len(targets)
	}
	proposal.Leave = len(proposal.Groups) == 0
	return proposal, result, nil
}
