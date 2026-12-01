package policy

import "errors"

// Command identifies an explicitly supported local operation.
type Command string

const (
	CommandGitStatus Command = "git_status"
	CommandGitDiff Command = "git_diff"
)

// Arguments returns fixed arguments, never caller-controlled shell text.
func (c Command) Arguments() ([]string, error) {
	switch c {
	case CommandGitStatus:
		return []string{"--no-pager", "--no-optional-locks", "status", "--short"}, nil
	case "git_log":
 return []string{"--no-pager","log","-1","--format=%H %s"},nil
 case CommandGitDiff:
		return []string{"--no-pager", "diff", "--no-ext-diff", "--no-textconv"}, nil
	default:
		return nil, errors.New("command denied")
	}
}
