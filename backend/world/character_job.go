package world

import (
	"fmt"
	"strings"

	"github.com/mmcdole/lunar"
)

type JobData struct {
	Name string
	Attributes AttributeBlock
	Skills SkillFlags
}

const JOB_DATA_FOLDER = "jobs"

func (world *World) loadJobData() []ScriptProblem {
	files, problems := world.scriptLoadFolder(JOB_DATA_FOLDER)

	world.JobData = make(map[string]*JobData)

	for _, file := range files {
		// Parse job data
		parser := newScriptParser(file.path, file.table)
		jobData := parser.parseJob(file.table)
		if jobData == nil {
			problems = append(problems, parser.problems...)
			continue
		}

		// Check for duplicates
		_, duplicateName := world.JobData[strings.ToLower(jobData.Name)]
		if duplicateName {
			parser.addProblem("name", fmt.Errorf("Job has name '%s' which is a duplicate of another job.", jobData.Name))
			problems = append(problems, parser.problems...)
			continue
		}

		world.JobData[strings.ToLower(jobData.Name)] = jobData
	}

	return problems
}

func (parser *ScriptParser) parseJob(table *lua.Table) *JobData {
	jobData := &JobData{}

	jobData.Name = parser.getString(table, "name")
	jobData.Attributes = parser.getAttributeBlock(table, "attributes")
	jobData.Skills = parser.getSkillFlags(table, "skills")

	parser.reportUnreadFields()

	if len(parser.problems) != 0 {
		return nil
	}

	return jobData
}
