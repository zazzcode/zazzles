// What Java makes of a text, for the two questions that the reader asks of the tokens.
//
// texts.tsv: where the comments and the string, text block and character literals stand,
// from the tokenizer of javac. assignments.tsv: which plain names a piece of code
// assigns, from the parse tree of javac. The tests of the reader need no Java.
//
// To make both files again, copy this file into an empty folder and run there, with an
// image that is already on the machine:
//
//   docker run --rm --network none -v "$PWD":/w -w /w maven:3.9.12-eclipse-temurin-25 \
//     java --add-exports jdk.compiler/com.sun.tools.javac.parser=ALL-UNNAMED \
//     --add-exports jdk.compiler/com.sun.tools.javac.util=ALL-UNNAMED JavaText.java
//
// Places are bytes of the UTF-8 text. In a text, a line feed, a carriage return, a tab and
// a backslash are written as escapes.
import com.sun.source.tree.*;
import com.sun.source.util.*;
import com.sun.tools.javac.parser.JavaTokenizer;
import com.sun.tools.javac.parser.ScannerFactory;
import com.sun.tools.javac.parser.Tokens;
import com.sun.tools.javac.util.Context;
import com.sun.tools.javac.util.Log;
import java.io.*;
import java.net.URI;
import java.nio.charset.StandardCharsets;
import java.nio.file.*;
import java.util.*;
import javax.tools.*;

public class JavaText {
    // Every sequence of up to three of these is a text.
    static final String[] PIECES = {"//", "/*", "*/", "/", "*", "\"", "\"\"\"", "'", "\\", "\n", "\r", "\r\n", " ", "x"};

    // Longer texts are drawn from these, most of which are whole.
    static final String[] PARTS = {"// x\n", "// \" '\n", "// /* x\r\n", "// x\r", "//\r\r\n", "/* x */", "/**/", "/*/ x /*/", "/* // */", "/* \" ' \"\"\" */", "/* x\r y */",
        "\"\"", "\"a\"", "\"\\\"\"", "\"\\\\\"", "\"//\"", "\"/*\"", "\" */ '\"", "\"\\t\\0\\177\\s\"", "'a'", "'\"'", "'\\''", "'\\\\'", "'/'", "'*'",
        "\"\"\"\n x\"\"\"", "\"\"\"\n /* \"\"\"", "\"\"\"\r\n // \"\"\"", "\"\"\"\r */ \"\"\"", "\"\"\" \t\f\n \\\"\"\" '\"\"\"", "\"\"\"\n \"\" \\\\\"\"\"", "\"\"\"\n \"\\\"\" \\\n\"\"\"",
        "\"\"\"x\"\"\"", "\"\"\" //\n\"\"\"", "x", ";", "+", "é", "\"漢\"", "/* é */", " ", "\t", "\n", "\r", "\r\n", "/", "*", "\"", "'", "\"\"\"", "/*", "*/", "//", "\\"};

    public static void main(String[] args) throws Exception {
        try (PrintStream out = new PrintStream("texts.tsv", StandardCharsets.UTF_8)) {
            text(out, "");
            for (String a : PIECES) {
                text(out, a);
                for (String b : PIECES) {
                    text(out, a + b);
                    for (String c : PIECES) text(out, a + b + c);
                }
            }
            Random random = new Random(858);
            for (int i = 0; i < 9000; i++) {
                StringBuilder s = new StringBuilder();
                // Two of three texts leave out the parts that are not whole.
                int parts = i % 3 == 0 ? PARTS.length : PARTS.length - 8;
                for (int n = 2 + random.nextInt(7); n > 0; n--) s.append(PARTS[random.nextInt(parts)]);
                text(out, s.toString());
            }
        }
        try (PrintStream out = new PrintStream("assignments.tsv", StandardCharsets.UTF_8)) {
            assignments(out);
        }
    }

    static String shown(String text) {
        return text.replace("\\", "\\\\").replace("\n", "\\n").replace("\r", "\\r").replace("\t", "\\t").replace("\f", "\\f");
    }

    static int bytes(String text, int place) { return text.substring(0, place).getBytes(StandardCharsets.UTF_8).length; }

    static class Tokenizer extends JavaTokenizer {
        final List<int[]> comments = new ArrayList<>();
        Tokenizer(ScannerFactory factory, String text) { super(factory, text.toCharArray(), text.length()); }
        @Override protected Tokens.Comment processComment(int start, int end, Tokens.Comment.CommentStyle style) {
            comments.add(new int[] {start, end});
            return super.processComment(start, end, style);
        }
    }

    static void text(PrintStream out, String text) {
        Context context = new Context();
        boolean[] refused = {false};
        context.put(DiagnosticListener.class, (DiagnosticListener<JavaFileObject>) d -> refused[0] |= d.getKind() == Diagnostic.Kind.ERROR);
        Log.instance(context).useSource(new Source(text));
        Tokenizer tokenizer = new Tokenizer(ScannerFactory.instance(context), text);
        List<String> spans = new ArrayList<>();
        List<int[]> literals = new ArrayList<>();
        Tokens.Token token;
        do {
            token = tokenizer.readToken();
            if (token.kind == Tokens.TokenKind.STRINGLITERAL || token.kind == Tokens.TokenKind.CHARLITERAL) literals.add(new int[] {token.pos, token.endPos});
        } while (token.kind != Tokens.TokenKind.EOF);
        TreeMap<Integer, String> all = new TreeMap<>();
        for (int[] c : tokenizer.comments) all.put(c[0], "c" + bytes(text, c[0]) + "-" + bytes(text, c[1]));
        for (int[] l : literals) all.put(l[0], "l" + bytes(text, l[0]) + "-" + bytes(text, l[1]));
        out.print(shown(text) + "\t" + (refused[0] ? "refused" : String.join(" ", all.values())) + "\n");
    }

    static class Source extends SimpleJavaFileObject {
        final String text;
        Source(String text) { super(URI.create("string:///C.java"), Kind.SOURCE); this.text = text; }
        @Override public CharSequence getCharContent(boolean ignore) { return text; }
    }

    static void assignments(PrintStream out) throws IOException {
        String[] steps = {"n++", "n--", "++n", "--n", "(n)++", "((n))--", "++(n)", "--((n))", "n /* c */ ++", "n // c\n--", "++ /* n */ n"};
        String[] sets = {"n = 2", "(n) = 2", "((n)) = 2", "n=-2", "n /* = */ = 2", "n\n= 2", "n = m = 2", "n = k++", "n = -m--"};
        String[] operators = {"+=", "-=", "*=", "/=", "%=", "&=", "|=", "^=", "<<=", ">>=", ">>>="};
        String[] signs = {"%", "-%", "- %", "+%", "+ %", "~%", "- -%", "-+~%", "(byte) %", "(int) %", "(long) -%", "(long) - %", "-(byte) %", "(%)", "-(%)", "(char) (%)", "k + %", "k - %", "k++ + %", "k-- - %", "% + k", "% - -k", "% * 2", "2 * %", "n % 2".replace("n %", "% %"), "b ? % : 1", "b ? 1 : -%", "b ? 1 : - %"};
        String[] places = {"k = @;", "f(@);", "f(k, @, m);", "v[@] = 1;", "v[@]++;", "k += @;", "if (@ > 5) { f(k); }", "if (5 >= @) f(m);", "switch ((int) @) { case 1: f(k); }", "for (; @ < 5; ) { }",
            "int z = @, y = k;", "g = () -> @;", "f(new int[]{@}[0]);", "do { } while (@ != 1);"};
        for (String place : places) {
            for (String sign : signs) {
                for (String step : steps) code(out, place.replace("@", sign.replaceFirst("%", java.util.regex.Matcher.quoteReplacement(step))));
                code(out, place.replace("@", sign.replaceFirst("%", "(n = 2)")));
                code(out, place.replace("@", sign.replaceFirst("%", "(n >>>= 1)")));
                code(out, place.replace("@", sign.replaceFirst("%", "n")));
            }
        }
        for (String set : sets) for (String around : new String[] {"@;", "f(@);", "if ((@) > 5) { }", "k = @;", "for (@; ; @) { }", "g = () -> @;"}) code(out, around.replace("@", set));
        for (String operator : operators) for (String target : new String[] {"n", "(n)", "o.n", "v[n]", "v[n++]"}) for (String value : new String[] {"2", "-2", "n", "m++", "(byte) m--"}) code(out, target + " " + operator + value + ";");
        for (String step : steps) code(out, step + ";");
        // No assignment of a plain name, or one of another name beside n.
        for (String other : new String[] {"n == 1", "n <= 1", "n >= 1", "n != 1", "n >> 1", "n >>> 1", "n << 1", "n < 1", "n > -1", "n - -1", "n + +1", "k++ + n", "k-- - n", "n - --k", "n + ++k", "n == k--", "-k++ + n",
            "k+++n", "n---k", "n-- -k", "n- --k", "\"n = 1\" + n", "/* n = 1 */ n", "n /* ++ */ + 1", "'=' + n", "o.n", "f(n)"}) code(out, "k = " + other + ";");
        for (String line : new String[] {"int n = 1;", "int n = 1, m = n++;", "int n[] = {1}, m;", "for (int n : v) { }", "for (int n = 0; n < 5; n++) { }", "for (int i = 0, j = 9; i < j; i++, j--) f(n);", "g = n -> n + 1;", "g = (n, m) -> n = 1;",
            "g = (int n) -> { n++; };", "o.n++;", "--o.n;", "++this.n;", "this.n = 1;", "o.p.n += 1;", "(o.n) = 1;", "-o.n++;", "v[n]++;", "++v[n];", "v[0]--;", "(byte) v[n]++;", "f().n = 1;", "try (A n = f()) { }", "try { } catch (E n) { n = null; }",
            "if (o instanceof A n) { n = null; }", "switch (k) { case 1 -> n = 9; default -> n--; }", "switch (k) { case K -> n++; default -> { } }", "k = switch (m) { case 1 -> -n++; default -> { yield (byte) n--; } };", "l: n = 1;", "@A(n = 1) int k = 2;",
            "synchronized (f(n = 1)) { m = 2; }", "assert (n = 1) > 0 : m++;", "class L { int n; void q() { n = 1; } }", "new A() { { n = 1; } };", "G<G<A>> n = null;", "b = n < m && m > (n);", "b = n <= m == m >= n;", "n = n-->0 ? 1 : 2;", "while (n --> 0) { }", "n=n+++n;"}) code(out, line);
    }

    static void code(PrintStream out, String body) throws IOException {
        String text = "class C { void m() { " + body + " } }";
        boolean[] refused = {false};
        JavacTask task = (JavacTask) ToolProvider.getSystemJavaCompiler().getTask(new StringWriter(), null, d -> refused[0] |= d.getKind() == Diagnostic.Kind.ERROR, List.of("-proc:none"), null, List.of(new Source(text)));
        CompilationUnitTree unit = task.parse().iterator().next();
        SourcePositions places = Trees.instance(task).getSourcePositions();
        TreeSet<String> names = new TreeSet<>(), others = new TreeSet<>();
        new TreeScanner<Void, Void>() {
            ExpressionTree inner(ExpressionTree n) {
                while (n instanceof ParenthesizedTree p) n = p.getExpression();
                return n;
            }
            void target(ExpressionTree tree) {
                ExpressionTree target = inner(tree);
                if (target instanceof IdentifierTree name) {
                    names.add(name.getName() + "@" + places.getStartPosition(unit, name));
                    return;
                }
                if (!(target instanceof MemberSelectTree) && !(target instanceof ArrayAccessTree)) refused[0] = true; // No variable.
                // The names in a field or an element that is assigned.
                new TreeScanner<Void, Void>() {
                    @Override public Void visitIdentifier(IdentifierTree n, Void v) { others.add(n.getName() + "@" + places.getStartPosition(unit, n)); return null; }
                    @Override public Void visitMemberSelect(MemberSelectTree n, Void v) {
                        others.add(n.getIdentifier() + "@" + (places.getEndPosition(unit, n) - n.getIdentifier().length()));
                        return super.visitMemberSelect(n, v);
                    }
                }.scan(target, null);
            }
            @Override public Void visitAnnotation(AnnotationTree n, Void v) { // Its elements look like assignments.
                for (ExpressionTree a : n.getArguments()) if (a instanceof AssignmentTree s) others.add(s.getVariable() + "@" + places.getStartPosition(unit, s));
                return null;
            }
            @Override public Void visitAssignment(AssignmentTree n, Void v) { target(n.getVariable()); return super.visitAssignment(n, v); }
            @Override public Void visitCompoundAssignment(CompoundAssignmentTree n, Void v) { target(n.getVariable()); return super.visitCompoundAssignment(n, v); }
            @Override public Void visitUnary(UnaryTree n, Void v) {
                switch (n.getKind()) {
                    case POSTFIX_INCREMENT, POSTFIX_DECREMENT, PREFIX_INCREMENT, PREFIX_DECREMENT -> target(n.getExpression());
                    default -> { }
                }
                return super.visitUnary(n, v);
            }
            @Override public Void visitVariable(VariableTree n, Void v) { // A declaration with a value.
                if (n.getInitializer() != null) others.add(n.getName() + "@declared");
                return super.visitVariable(n, v);
            }
        }.scan(unit, null);
        if (refused[0]) names.clear();
        out.print(shown(text) + "\t" + (refused[0] ? "refused" : String.join(" ", names)) + "\t" + (refused[0] ? "" : String.join(" ", others)) + "\n");
    }
}
