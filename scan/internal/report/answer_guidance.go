package report

import (
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// documentOperationV2 is the earlier document operation protocol: the same
// questions and request_control choices without operand facts.
const documentOperationV2 = "document-operation-v2"

// documentValueAction ends the actions of every request_control answer of a
// confirmed MongoDB document operation: the generic NoSQL actions it replaces
// held the scalar rule, and every answer's repair still compares or stores
// request values.
const documentValueAction = "Every request value that ends up compared or stored must have the expected type, a primitive wherever a primitive is expected, checked before the call. In a query filter, $eq around the value has the same effect. Inside an aggregation or update-pipeline expression, wrap the value in $literal even after the type check: a string that begins with $ is a field path there and an object is evaluated."

// documentReachAction closes every answer's actions. It is a question, not a
// claim about the code: a repair that keeps every value data can still let an
// ordinary value reach a record the caller should not.
const documentReachAction = "Then ask what the repaired call can still reach: with an ordinary value, can the request select, create, change, delete or confirm a record or field this caller should not reach? If so, look at comparable operations in this project, first those on the same collection, for the intended condition, and set it in code where the request cannot replace it."

// documentControlActions fit each request_control answer of a confirmed
// MongoDB document operation; documentValueAction and documentReachAction follow each list. Each is
// conditional on the kind of input the answer names; none says the other
// kinds are absent.
var documentControlActions = map[string][]string{
	"operator": {
		"Where the request supplies keys, a whole filter, a stage, a pipeline or a command, build it in code from named request fields instead.",
		"Where request parts are spread or merged into a filter, a later or nested part can replace or widen a fixed condition and the request chooses the keys: build the filter from named fields, with the fixed conditions last.",
	},
	"expression_text": {
		"Pass no request text into server-side JavaScript ($where, $function, $accumulator, mapReduce). Express a condition with query operators and a computation with aggregation stages instead.",
		"Inside an aggregation or update-pipeline expression, a string that begins with $ is read as a field path and an object is evaluated: wrap the request value in $literal, or, in $set and $addFields, accept only a number or boolean. Where the request is meant to choose a field, map it to a fixed list of field names instead.",
	},
	"pattern": {
		"Escape every regular-expression metacharacter in the request value before it enters a pattern, or compare the whole value instead.",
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
	"statement_text": "Pass each request value apart from the statement text, through the database library's placeholder or bind API, so it arrives as a bound value. Keep SQL query, update and insert structure separate from data. A bound LIKE value still widens the match with % and _; escape them, with an ESCAPE clause where the database needs one, when the value must match literally.",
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
			return append(append([]string(nil), fit...), documentValueAction, documentReachAction)
		}
	case u.Kind == "sql_query_candidate" && u.APIModel.ID == analysispacks.SQLTextContract &&
		a.QuestionVersion == analysispacks.SQLTextOperationProtocol && len(actions) > 0:
		if fit := sqlTextControlActions[control]; fit != "" {
			return append([]string{fit}, actions[1:]...)
		}
	}
	return actions
}
