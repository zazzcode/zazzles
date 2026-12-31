package analysispacks

// PHPContentEffect is a builtin's conservative content-flow contract. It says
// nothing about validation or encoding suitability in a sink context.
type PHPContentEffect struct {
	Argument         int
	MutatesArgument  bool
	MinArgs, MaxArgs int
	// SummaryMin is zero for calls excluded from helper summaries.
	SummaryMin int
	// SummaryMax can be lower than MaxArgs for the same function.
	SummaryMax int
}

// The PHP reader also uses these keys before or outside the content fallback.
const (
	// PHPJSONDecode selects the earlier case for a decoded request body.
	PHPJSONDecode = "json_decode"
	// PHPBase64Decode also identifies the decoder in transfer records.
	PHPBase64Decode = "base64_decode"
	// PHPBase64Encode also identifies the encoder in recovery records.
	PHPBase64Encode = "base64_encode"
	// PHPAddSlashes is the one content function in the Twig text set.
	PHPAddSlashes = "addslashes"
)

// phpContentEffects supplies the existing closed subset to the PHP table.
// The reader checks the binding before applying an effect.
func phpContentEffects() map[string]PHPContentEffect {
	return map[string]PHPContentEffect{
		"array_shift":   {MutatesArgument: true, MinArgs: 1, MaxArgs: 1},
		PHPJSONDecode:   {MinArgs: 1, MaxArgs: 4, SummaryMin: 1, SummaryMax: 4},
		PHPBase64Decode: {MinArgs: 1, MaxArgs: 2, SummaryMin: 1, SummaryMax: 1},
		PHPBase64Encode: {MinArgs: 1, MaxArgs: 1, SummaryMin: 1, SummaryMax: 1},
		PHPAddSlashes:   {MinArgs: 1, MaxArgs: 1, SummaryMin: 1, SummaryMax: 1},
		"strrpos":       {MinArgs: 2, MaxArgs: 3, SummaryMin: 2, SummaryMax: 3},
	}
}
