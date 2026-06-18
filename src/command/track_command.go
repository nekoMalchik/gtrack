package command

import (
	"fmt"
	"os"

	"github.com/VitalyKondratiev/gtrack/src/config"
	"github.com/VitalyKondratiev/gtrack/src/jira"
)

type trackCommand struct {
	issueKey string
	durStr   string
	comment  string
}

func TrackCommand(args []string) *trackCommand {
	switch len(args) {
	case 1:
		return &trackCommand{durStr: args[0]}
	case 2:
		return &trackCommand{issueKey: args[0], durStr: args[1]}
	case 3:
		return &trackCommand{issueKey: args[0], durStr: args[1], comment: args[2]}
	default:
		fmt.Println("Usage: gtrack track [ISSUE-KEY] <duration> [\"comment\"]")
		fmt.Println("Examples: gtrack track 2h30m")
		fmt.Println("          gtrack track PROJECT-123 2h30m")
		fmt.Println("          gtrack track PROJECT-123 2h30m \"code review\"")
		os.Exit(1)
		return nil
	}
}

func (cmd *trackCommand) Execute() {
	gconfig := (config.GlobalConfig{}).LoadConfig(true)
	var _jira jira.Jira
	var issue jira.JiraIssue

	if cmd.issueKey == "" {
		if len(gconfig.Jira) > 1 {
			jiraIndex := gconfig.SelectJiraInstance([]int{})
			_jira = jira.Jira{Config: gconfig.Jira[jiraIndex]}
		} else {
			_jira = jira.Jira{Config: gconfig.Jira[0]}
		}
		issue = _jira.SelectIssue()
	} else {
		var lastJira jira.Jira
		var lastIssue jira.JiraIssue
		issuesByInstances := make(map[int]jira.JiraIssue)
		for jiraIndex, jiraConfig := range gconfig.Jira {
			lastJira = jira.Jira{Config: jiraConfig}
			lastIssue = lastJira.GetIssueByKey(cmd.issueKey)
			if lastIssue.Id != 0 {
				issuesByInstances[jiraIndex] = lastIssue
			}
		}
		if len(issuesByInstances) == 0 {
			fmt.Printf("Issue '%v' not found in available Jira instances\n", cmd.issueKey)
			os.Exit(1)
		}
		var jiraIndexes []int
		issues := make(map[int]jira.JiraIssue)
		for jiraIndex, _issue := range issuesByInstances {
			jiraIndexes = append(jiraIndexes, jiraIndex)
			issues[jiraIndex] = _issue
		}
		var jiraIndex int
		if len(issuesByInstances) > 1 {
			jiraIndex = gconfig.SelectJiraInstance(jiraIndexes)
		} else {
			jiraIndex = jiraIndexes[0]
		}
		issue = issues[jiraIndex]
		_jira = jira.Jira{Config: gconfig.Jira[jiraIndex]}
	}

	_jira.TrackIssue(issue, cmd.durStr, cmd.comment)
}
