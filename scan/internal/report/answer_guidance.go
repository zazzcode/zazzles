package report

import (
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// documentOperationV2 is the earlier document operation protocol: the same
// questions and request_control choices without operand facts.
const documentOperationV2 = "document-operation-v2"

// documentControlActions fit each request_control answer of a confirmed
// MongoDB document operation. Each is conditional on the kind of input the
// answer names; none says the other kinds are absent.
var documentControlActions = map[string][]string{
	"operator": {
		"Where a compared value is expected, require a primitive of the expected type before the call, or put the value under $eq, so an object or array cannot act as operators.",
		"Where the request supplies keys, a whole filter, a stage, a pipeline or a command, build it in code from named request fields instead.",
		"Where request parts are spread or merged into a filter, a later or nested part can replace or widen a fixed condition: write the fixed conditions last, or outside what the request can reach.",
	},
	"expression_text": {
		"Pass no request text into server-side JavaScript ($where, $function, $accumulator, mapReduce); express the condition with query operators and compared values.",
		"Inside an aggregation or update-pipeline expression a string that begins with $ is read as a field path: wrap the request value in $literal, or require a non-string type.",
	},
	"pattern": {
		"Escape every regular-expression metacharacter in the request value before it enters a pattern, or compare the whole value instead of matching a pattern.",
	},
	"name": {
		"Map the request value to a fixed list of field, sort, projection, collection or database names held in code, with an own-property lookup, so that only a listed name can be chosen.",
	},
	"written_fields": {
		"Copy only named fields from the request into the update or the stored document; do not pass a request object as the update, as an update operator's operand or as the document.",
	},
}

// sqlTextControlActions replace the binding action of a confirmed SQL text
// record (no driver contract) by the answer's kind of input.
var sqlTextControlActions = map[string]string{
	"statement_text": "Pass each request value apart from the statement text, through the database library's placeholder or bind API, so it arrives as a bound value. Keep SQL query, update and insert structure separate from data.",
	"name":           "A table or column name, an ordering or a keyword cannot be bound: map the request value to a fixed list of names or keywords held in code, and put only a listed one into the statement text.",
}

// answerActions returns the kind actions of a finding, replaced where the
// saved model answer of a confirmed record names the kind of input that
// changes the operation. Any other record keeps actions unchanged.
func answerActions(u analysis.CandidateUse, f analysis.Finding, actions []string) []string {
	a := u.Assessment
	if f.Status != "confirmed_vulnerability" || u.APIModel == nil || a.Status != "completed" {
		return actions
	}
	control := a.Answers["request_control"]
	switch {
	case u.Kind == "nosql_query_candidate" && u.APIModel.ID == analysispacks.MongoDBDocumentContract &&
		(a.QuestionVersion == analysispacks.DocumentOperationProtocol || a.QuestionVersion == documentOperationV2):
		if fit := documentControlActions[control]; fit != nil {
			return append([]string(nil), fit...)
		}
	case u.Kind == "sql_query_candidate" && u.APIModel.ID == analysispacks.SQLTextContract &&
		a.QuestionVersion == analysispacks.SQLTextOperationProtocol && len(actions) > 0:
		if fit := sqlTextControlActions[control]; fit != "" {
			return append([]string{fit}, actions[1:]...)
		}
	}
	return actions
}
