// The results of the operators of a Java constant expression, worked out by Java.
// TestJavaConstantResults compares them with the reader and needs no Java.
//
// results.tsv is what this program prints. To make it again, copy this file into an
// empty folder and run there, with an image that is already on the machine:
//
//   docker run --rm --network none -v "$PWD":/w -w /w maven:3.9.12-eclipse-temurin-25 \
//     sh -c 'javac ConstantResults.java && java ConstantResults > results.tsv'
//
// A row has the Java text, the type that Java gives it and the result, or "none" when
// Java throws. A character is its number. In a string, a unit that does not print is
// written as an escape. A row of statements tells what the variable x holds after them.
import java.io.PrintStream;
import java.nio.charset.StandardCharsets;

public class ConstantResults {
    static final int[] INTS = {0, 1, -1, -7, 10, 31, 33, -33, 65536, Integer.MAX_VALUE, Integer.MIN_VALUE};
    static final long[] LONGS = {0, 1, -7, 63, 65, -65, 4294967296L, Long.MAX_VALUE, Long.MIN_VALUE};
    static final char[] CHARS = {0, 'A', 'é', '漢', 0xFFFF};
    static final byte[] BYTES = {0, 1, -1, Byte.MAX_VALUE, Byte.MIN_VALUE};
    static final short[] SHORTS = {0, 1, 300, Short.MAX_VALUE, Short.MIN_VALUE};
    static final boolean[] TRUTHS = {true, false};
    static final String[] STRINGS = {"", "a", "é漢", " 1"};

    static final PrintStream OUT = new PrintStream(System.out, false, StandardCharsets.UTF_8);

    static void print(String text, String type, String result) {
        OUT.print(text + "\t" + type + "\t" + result + "\n");
    }

    // The compiler picks the method by the type of the expression.
    static void row(String text, int v) { print(text, "int", "" + v); }
    static void row(String text, long v) { print(text, "long", "" + v); }
    static void row(String text, char v) { print(text, "char", "" + (int) v); }
    static void row(String text, byte v) { print(text, "byte", "" + v); }
    static void row(String text, short v) { print(text, "short", "" + v); }
    static void row(String text, boolean v) { print(text, "boolean", "" + v); }
    static void row(String text, String v) {
        StringBuilder shown = new StringBuilder();
        for (char c : v.toCharArray()) {
            shown.append(c < ' ' || c == 0xFFFF ? String.format("\\u%04x", (int) c) : "" + c);
        }
        print(text, "String", shown.toString());
    }
    static void none(String text) { print(text, "none", ""); }

    static String text(int v) { return v < 0 ? "(" + v + ")" : "" + v; }
    static String text(long v) { return v < 0 ? "(" + v + "L)" : v + "L"; }
    static String text(char v) { return v >= '0' && v < 0xFFFF ? "'" + v + "'" : "((char) " + (int) v + ")"; }
    static String text(byte v) { return "((byte) " + v + ")"; }
    static String text(short v) { return "((short) " + v + ")"; }
    static String text(boolean v) { return "" + v; }
    static String text(String v) { return "\"" + v + "\""; }

    public static void main(String[] args) {
        for (int a : INTS) for (int b : INTS) pair(a, b);
        for (long a : LONGS) for (long b : LONGS) pair(a, b);
        for (int a : INTS) for (long b : LONGS) pair(a, b);
        for (long a : LONGS) for (int b : INTS) pair(a, b);
        for (char a : CHARS) for (int b : INTS) pair(a, b);
        for (int a : INTS) for (char b : CHARS) pair(a, b);
        for (char a : CHARS) for (char b : CHARS) pair(a, b);
        for (byte a : BYTES) for (short b : SHORTS) pair(a, b);
        for (short a : SHORTS) for (long b : LONGS) pair(a, b);
        for (int a : INTS) single(a);
        for (long a : LONGS) single(a);
        for (char a : CHARS) single(a);
        for (byte a : BYTES) single(a);
        for (short a : SHORTS) single(a);
        for (boolean a : TRUTHS) {
            row("!" + text(a), !a);
            row("(boolean) " + text(a), (boolean) a);
            for (boolean b : TRUTHS) pair(a, b);
        }
        for (String a : STRINGS) {
            row("(String) " + text(a), (String) a);
            for (String b : STRINGS) join(a, b);
            for (int b : INTS) join(a, b);
            for (long b : LONGS) join(a, b);
            for (char b : CHARS) join(a, b);
            for (byte b : BYTES) join(a, b);
            for (short b : SHORTS) join(a, b);
            for (boolean b : TRUTHS) join(a, b);
        }
        literals();
        OUT.flush();
    }

    static void pair(int a, int b) {
        String l = text(a), r = text(b);
        row(l + " + " + r, a + b);
        row(l + " - " + r, a - b);
        row(l + " * " + r, a * b);
        row(l + " & " + r, a & b);
        row(l + " | " + r, a | b);
        row(l + " ^ " + r, a ^ b);
        row(l + " << " + r, a << b);
        row(l + " >> " + r, a >> b);
        row(l + " >>> " + r, a >>> b);
        row(l + " < " + r, a < b);
        row(l + " > " + r, a > b);
        row(l + " <= " + r, a <= b);
        row(l + " >= " + r, a >= b);
        row(l + " == " + r, a == b);
        row(l + " != " + r, a != b);
        try { row(l + " / " + r, a / b); } catch (ArithmeticException e) { none(l + " / " + r); }
        try { row(l + " % " + r, a % b); } catch (ArithmeticException e) { none(l + " % " + r); }
        { int x = a; x += b; row("int x = " + l + "; x += " + r + ";", x); }
        { int x = a; x -= b; row("int x = " + l + "; x -= " + r + ";", x); }
        { int x = a; x *= b; row("int x = " + l + "; x *= " + r + ";", x); }
        { int x = a; x &= b; row("int x = " + l + "; x &= " + r + ";", x); }
        { int x = a; x |= b; row("int x = " + l + "; x |= " + r + ";", x); }
        { int x = a; x ^= b; row("int x = " + l + "; x ^= " + r + ";", x); }
        { int x = a; x <<= b; row("int x = " + l + "; x <<= " + r + ";", x); }
        { int x = a; x >>= b; row("int x = " + l + "; x >>= " + r + ";", x); }
        { int x = a; x >>>= b; row("int x = " + l + "; x >>>= " + r + ";", x); }
        row("true ? " + l + " : " + r, TRUTHS[0] ? a : b);
        row("false ? " + l + " : " + r, TRUTHS[1] ? a : b);
        row("(true ? " + l + " : " + r + ") + 1", (TRUTHS[0] ? a : b) + 1);
    }

    static void pair(long a, long b) {
        String l = text(a), r = text(b);
        row(l + " + " + r, a + b);
        row(l + " - " + r, a - b);
        row(l + " * " + r, a * b);
        row(l + " & " + r, a & b);
        row(l + " | " + r, a | b);
        row(l + " ^ " + r, a ^ b);
        row(l + " << " + r, a << b);
        row(l + " >> " + r, a >> b);
        row(l + " >>> " + r, a >>> b);
        row(l + " < " + r, a < b);
        row(l + " > " + r, a > b);
        row(l + " <= " + r, a <= b);
        row(l + " >= " + r, a >= b);
        row(l + " == " + r, a == b);
        row(l + " != " + r, a != b);
        try { row(l + " / " + r, a / b); } catch (ArithmeticException e) { none(l + " / " + r); }
        try { row(l + " % " + r, a % b); } catch (ArithmeticException e) { none(l + " % " + r); }
        { long x = a; x += b; row("long x = " + l + "; x += " + r + ";", x); }
        { long x = a; x -= b; row("long x = " + l + "; x -= " + r + ";", x); }
        { long x = a; x *= b; row("long x = " + l + "; x *= " + r + ";", x); }
        { long x = a; x &= b; row("long x = " + l + "; x &= " + r + ";", x); }
        { long x = a; x |= b; row("long x = " + l + "; x |= " + r + ";", x); }
        { long x = a; x ^= b; row("long x = " + l + "; x ^= " + r + ";", x); }
        { long x = a; x <<= b; row("long x = " + l + "; x <<= " + r + ";", x); }
        { long x = a; x >>= b; row("long x = " + l + "; x >>= " + r + ";", x); }
        { long x = a; x >>>= b; row("long x = " + l + "; x >>>= " + r + ";", x); }
        row("true ? " + l + " : " + r, TRUTHS[0] ? a : b);
        row("false ? " + l + " : " + r, TRUTHS[1] ? a : b);
        row("(true ? " + l + " : " + r + ") + 1", (TRUTHS[0] ? a : b) + 1);
    }

    static void pair(int a, long b) {
        String l = text(a), r = text(b);
        row(l + " + " + r, a + b);
        row(l + " - " + r, a - b);
        row(l + " * " + r, a * b);
        row(l + " & " + r, a & b);
        row(l + " | " + r, a | b);
        row(l + " ^ " + r, a ^ b);
        row(l + " << " + r, a << b);
        row(l + " >> " + r, a >> b);
        row(l + " >>> " + r, a >>> b);
        row(l + " < " + r, a < b);
        row(l + " > " + r, a > b);
        row(l + " <= " + r, a <= b);
        row(l + " >= " + r, a >= b);
        row(l + " == " + r, a == b);
        row(l + " != " + r, a != b);
        try { row(l + " / " + r, a / b); } catch (ArithmeticException e) { none(l + " / " + r); }
        try { row(l + " % " + r, a % b); } catch (ArithmeticException e) { none(l + " % " + r); }
        { int x = a; x += b; row("int x = " + l + "; x += " + r + ";", x); }
        { int x = a; x -= b; row("int x = " + l + "; x -= " + r + ";", x); }
        { int x = a; x *= b; row("int x = " + l + "; x *= " + r + ";", x); }
        { int x = a; x &= b; row("int x = " + l + "; x &= " + r + ";", x); }
        { int x = a; x |= b; row("int x = " + l + "; x |= " + r + ";", x); }
        { int x = a; x ^= b; row("int x = " + l + "; x ^= " + r + ";", x); }
        { int x = a; x <<= b; row("int x = " + l + "; x <<= " + r + ";", x); }
        { int x = a; x >>= b; row("int x = " + l + "; x >>= " + r + ";", x); }
        { int x = a; x >>>= b; row("int x = " + l + "; x >>>= " + r + ";", x); }
        row("true ? " + l + " : " + r, TRUTHS[0] ? a : b);
        row("false ? " + l + " : " + r, TRUTHS[1] ? a : b);
        row("(true ? " + l + " : " + r + ") + 1", (TRUTHS[0] ? a : b) + 1);
    }

    static void pair(long a, int b) {
        String l = text(a), r = text(b);
        row(l + " + " + r, a + b);
        row(l + " - " + r, a - b);
        row(l + " * " + r, a * b);
        row(l + " & " + r, a & b);
        row(l + " | " + r, a | b);
        row(l + " ^ " + r, a ^ b);
        row(l + " << " + r, a << b);
        row(l + " >> " + r, a >> b);
        row(l + " >>> " + r, a >>> b);
        row(l + " < " + r, a < b);
        row(l + " > " + r, a > b);
        row(l + " <= " + r, a <= b);
        row(l + " >= " + r, a >= b);
        row(l + " == " + r, a == b);
        row(l + " != " + r, a != b);
        try { row(l + " / " + r, a / b); } catch (ArithmeticException e) { none(l + " / " + r); }
        try { row(l + " % " + r, a % b); } catch (ArithmeticException e) { none(l + " % " + r); }
        { long x = a; x += b; row("long x = " + l + "; x += " + r + ";", x); }
        { long x = a; x -= b; row("long x = " + l + "; x -= " + r + ";", x); }
        { long x = a; x *= b; row("long x = " + l + "; x *= " + r + ";", x); }
        { long x = a; x &= b; row("long x = " + l + "; x &= " + r + ";", x); }
        { long x = a; x |= b; row("long x = " + l + "; x |= " + r + ";", x); }
        { long x = a; x ^= b; row("long x = " + l + "; x ^= " + r + ";", x); }
        { long x = a; x <<= b; row("long x = " + l + "; x <<= " + r + ";", x); }
        { long x = a; x >>= b; row("long x = " + l + "; x >>= " + r + ";", x); }
        { long x = a; x >>>= b; row("long x = " + l + "; x >>>= " + r + ";", x); }
        row("true ? " + l + " : " + r, TRUTHS[0] ? a : b);
        row("false ? " + l + " : " + r, TRUTHS[1] ? a : b);
        row("(true ? " + l + " : " + r + ") + 1", (TRUTHS[0] ? a : b) + 1);
    }

    static void pair(char a, int b) {
        String l = text(a), r = text(b);
        row(l + " + " + r, a + b);
        row(l + " - " + r, a - b);
        row(l + " * " + r, a * b);
        row(l + " & " + r, a & b);
        row(l + " | " + r, a | b);
        row(l + " ^ " + r, a ^ b);
        row(l + " << " + r, a << b);
        row(l + " >> " + r, a >> b);
        row(l + " >>> " + r, a >>> b);
        row(l + " < " + r, a < b);
        row(l + " > " + r, a > b);
        row(l + " <= " + r, a <= b);
        row(l + " >= " + r, a >= b);
        row(l + " == " + r, a == b);
        row(l + " != " + r, a != b);
        try { row(l + " / " + r, a / b); } catch (ArithmeticException e) { none(l + " / " + r); }
        try { row(l + " % " + r, a % b); } catch (ArithmeticException e) { none(l + " % " + r); }
        { char x = a; x += b; row("char x = " + l + "; x += " + r + ";", x); }
        { char x = a; x -= b; row("char x = " + l + "; x -= " + r + ";", x); }
        { char x = a; x *= b; row("char x = " + l + "; x *= " + r + ";", x); }
        { char x = a; x &= b; row("char x = " + l + "; x &= " + r + ";", x); }
        { char x = a; x |= b; row("char x = " + l + "; x |= " + r + ";", x); }
        { char x = a; x ^= b; row("char x = " + l + "; x ^= " + r + ";", x); }
        { char x = a; x <<= b; row("char x = " + l + "; x <<= " + r + ";", x); }
        { char x = a; x >>= b; row("char x = " + l + "; x >>= " + r + ";", x); }
        { char x = a; x >>>= b; row("char x = " + l + "; x >>>= " + r + ";", x); }
    }

    static void pair(int a, char b) {
        String l = text(a), r = text(b);
        row(l + " + " + r, a + b);
        row(l + " - " + r, a - b);
        row(l + " * " + r, a * b);
        row(l + " & " + r, a & b);
        row(l + " | " + r, a | b);
        row(l + " ^ " + r, a ^ b);
        row(l + " << " + r, a << b);
        row(l + " >> " + r, a >> b);
        row(l + " >>> " + r, a >>> b);
        row(l + " < " + r, a < b);
        row(l + " > " + r, a > b);
        row(l + " <= " + r, a <= b);
        row(l + " >= " + r, a >= b);
        row(l + " == " + r, a == b);
        row(l + " != " + r, a != b);
        try { row(l + " / " + r, a / b); } catch (ArithmeticException e) { none(l + " / " + r); }
        try { row(l + " % " + r, a % b); } catch (ArithmeticException e) { none(l + " % " + r); }
        { int x = a; x += b; row("int x = " + l + "; x += " + r + ";", x); }
        { int x = a; x -= b; row("int x = " + l + "; x -= " + r + ";", x); }
        { int x = a; x *= b; row("int x = " + l + "; x *= " + r + ";", x); }
        { int x = a; x &= b; row("int x = " + l + "; x &= " + r + ";", x); }
        { int x = a; x |= b; row("int x = " + l + "; x |= " + r + ";", x); }
        { int x = a; x ^= b; row("int x = " + l + "; x ^= " + r + ";", x); }
        { int x = a; x <<= b; row("int x = " + l + "; x <<= " + r + ";", x); }
        { int x = a; x >>= b; row("int x = " + l + "; x >>= " + r + ";", x); }
        { int x = a; x >>>= b; row("int x = " + l + "; x >>>= " + r + ";", x); }
    }

    static void pair(char a, char b) {
        String l = text(a), r = text(b);
        row(l + " + " + r, a + b);
        row(l + " - " + r, a - b);
        row(l + " * " + r, a * b);
        row(l + " & " + r, a & b);
        row(l + " | " + r, a | b);
        row(l + " ^ " + r, a ^ b);
        row(l + " << " + r, a << b);
        row(l + " >> " + r, a >> b);
        row(l + " >>> " + r, a >>> b);
        row(l + " < " + r, a < b);
        row(l + " > " + r, a > b);
        row(l + " <= " + r, a <= b);
        row(l + " >= " + r, a >= b);
        row(l + " == " + r, a == b);
        row(l + " != " + r, a != b);
        try { row(l + " / " + r, a / b); } catch (ArithmeticException e) { none(l + " / " + r); }
        try { row(l + " % " + r, a % b); } catch (ArithmeticException e) { none(l + " % " + r); }
        { char x = a; x += b; row("char x = " + l + "; x += " + r + ";", x); }
        { char x = a; x -= b; row("char x = " + l + "; x -= " + r + ";", x); }
        { char x = a; x *= b; row("char x = " + l + "; x *= " + r + ";", x); }
        { char x = a; x &= b; row("char x = " + l + "; x &= " + r + ";", x); }
        { char x = a; x |= b; row("char x = " + l + "; x |= " + r + ";", x); }
        { char x = a; x ^= b; row("char x = " + l + "; x ^= " + r + ";", x); }
        { char x = a; x <<= b; row("char x = " + l + "; x <<= " + r + ";", x); }
        { char x = a; x >>= b; row("char x = " + l + "; x >>= " + r + ";", x); }
        { char x = a; x >>>= b; row("char x = " + l + "; x >>>= " + r + ";", x); }
        row("true ? " + l + " : " + r, TRUTHS[0] ? a : b);
        row("false ? " + l + " : " + r, TRUTHS[1] ? a : b);
        row("(true ? " + l + " : " + r + ") + 1", (TRUTHS[0] ? a : b) + 1);
    }

    static void pair(byte a, short b) {
        String l = text(a), r = text(b);
        row(l + " + " + r, a + b);
        row(l + " - " + r, a - b);
        row(l + " * " + r, a * b);
        row(l + " & " + r, a & b);
        row(l + " | " + r, a | b);
        row(l + " ^ " + r, a ^ b);
        row(l + " << " + r, a << b);
        row(l + " >> " + r, a >> b);
        row(l + " >>> " + r, a >>> b);
        row(l + " < " + r, a < b);
        row(l + " > " + r, a > b);
        row(l + " <= " + r, a <= b);
        row(l + " >= " + r, a >= b);
        row(l + " == " + r, a == b);
        row(l + " != " + r, a != b);
        try { row(l + " / " + r, a / b); } catch (ArithmeticException e) { none(l + " / " + r); }
        try { row(l + " % " + r, a % b); } catch (ArithmeticException e) { none(l + " % " + r); }
        { byte x = a; x += b; row("byte x = " + l + "; x += " + r + ";", x); }
        { byte x = a; x -= b; row("byte x = " + l + "; x -= " + r + ";", x); }
        { byte x = a; x *= b; row("byte x = " + l + "; x *= " + r + ";", x); }
        { byte x = a; x &= b; row("byte x = " + l + "; x &= " + r + ";", x); }
        { byte x = a; x |= b; row("byte x = " + l + "; x |= " + r + ";", x); }
        { byte x = a; x ^= b; row("byte x = " + l + "; x ^= " + r + ";", x); }
        { byte x = a; x <<= b; row("byte x = " + l + "; x <<= " + r + ";", x); }
        { byte x = a; x >>= b; row("byte x = " + l + "; x >>= " + r + ";", x); }
        { byte x = a; x >>>= b; row("byte x = " + l + "; x >>>= " + r + ";", x); }
        row("true ? " + l + " : " + r, TRUTHS[0] ? a : b);
        row("false ? " + l + " : " + r, TRUTHS[1] ? a : b);
        row("(true ? " + l + " : " + r + ") + 1", (TRUTHS[0] ? a : b) + 1);
    }

    static void pair(short a, long b) {
        String l = text(a), r = text(b);
        row(l + " + " + r, a + b);
        row(l + " - " + r, a - b);
        row(l + " * " + r, a * b);
        row(l + " & " + r, a & b);
        row(l + " | " + r, a | b);
        row(l + " ^ " + r, a ^ b);
        row(l + " << " + r, a << b);
        row(l + " >> " + r, a >> b);
        row(l + " >>> " + r, a >>> b);
        row(l + " < " + r, a < b);
        row(l + " > " + r, a > b);
        row(l + " <= " + r, a <= b);
        row(l + " >= " + r, a >= b);
        row(l + " == " + r, a == b);
        row(l + " != " + r, a != b);
        try { row(l + " / " + r, a / b); } catch (ArithmeticException e) { none(l + " / " + r); }
        try { row(l + " % " + r, a % b); } catch (ArithmeticException e) { none(l + " % " + r); }
        { short x = a; x += b; row("short x = " + l + "; x += " + r + ";", x); }
        { short x = a; x -= b; row("short x = " + l + "; x -= " + r + ";", x); }
        { short x = a; x *= b; row("short x = " + l + "; x *= " + r + ";", x); }
        { short x = a; x &= b; row("short x = " + l + "; x &= " + r + ";", x); }
        { short x = a; x |= b; row("short x = " + l + "; x |= " + r + ";", x); }
        { short x = a; x ^= b; row("short x = " + l + "; x ^= " + r + ";", x); }
        { short x = a; x <<= b; row("short x = " + l + "; x <<= " + r + ";", x); }
        { short x = a; x >>= b; row("short x = " + l + "; x >>= " + r + ";", x); }
        { short x = a; x >>>= b; row("short x = " + l + "; x >>>= " + r + ";", x); }
        row("true ? " + l + " : " + r, TRUTHS[0] ? a : b);
        row("false ? " + l + " : " + r, TRUTHS[1] ? a : b);
        row("(true ? " + l + " : " + r + ") + 1", (TRUTHS[0] ? a : b) + 1);
    }

    static void single(int a) {
        String t = text(a);
        row(t, a);
        row("+" + t, +a);
        row("-" + t, -a);
        row("~" + t, ~a);
        row("(byte) " + t, (byte) a);
        row("(short) " + t, (short) a);
        row("(char) " + t, (char) a);
        row("(int) " + t, (int) a);
        row("(long) " + t, (long) a);
        { int x = a; x++; row("int x = " + t + "; x++;", x); }
        { int x = a; x--; row("int x = " + t + "; x--;", x); }
    }

    static void single(long a) {
        String t = text(a);
        row(t, a);
        row("+" + t, +a);
        row("-" + t, -a);
        row("~" + t, ~a);
        row("(byte) " + t, (byte) a);
        row("(short) " + t, (short) a);
        row("(char) " + t, (char) a);
        row("(int) " + t, (int) a);
        row("(long) " + t, (long) a);
        { long x = a; x++; row("long x = " + t + "; x++;", x); }
        { long x = a; x--; row("long x = " + t + "; x--;", x); }
    }

    static void single(char a) {
        String t = text(a);
        row(t, a);
        row("+" + t, +a);
        row("-" + t, -a);
        row("~" + t, ~a);
        row("(byte) " + t, (byte) a);
        row("(short) " + t, (short) a);
        row("(char) " + t, (char) a);
        row("(int) " + t, (int) a);
        row("(long) " + t, (long) a);
        { char x = a; x++; row("char x = " + t + "; x++;", x); }
        { char x = a; x--; row("char x = " + t + "; x--;", x); }
    }

    static void single(byte a) {
        String t = text(a);
        row(t, a);
        row("+" + t, +a);
        row("-" + t, -a);
        row("~" + t, ~a);
        row("(byte) " + t, (byte) a);
        row("(short) " + t, (short) a);
        row("(char) " + t, (char) a);
        row("(int) " + t, (int) a);
        row("(long) " + t, (long) a);
        { byte x = a; x++; row("byte x = " + t + "; x++;", x); }
        { byte x = a; x--; row("byte x = " + t + "; x--;", x); }
    }

    static void single(short a) {
        String t = text(a);
        row(t, a);
        row("+" + t, +a);
        row("-" + t, -a);
        row("~" + t, ~a);
        row("(byte) " + t, (byte) a);
        row("(short) " + t, (short) a);
        row("(char) " + t, (char) a);
        row("(int) " + t, (int) a);
        row("(long) " + t, (long) a);
        { short x = a; x++; row("short x = " + t + "; x++;", x); }
        { short x = a; x--; row("short x = " + t + "; x--;", x); }
    }

    static void pair(boolean a, boolean b) {
        String l = text(a), r = text(b);
        row(l + " && " + r, a && b);
        row(l + " || " + r, a || b);
        row(l + " & " + r, a & b);
        row(l + " | " + r, a | b);
        row(l + " ^ " + r, a ^ b);
        row(l + " == " + r, a == b);
        row(l + " != " + r, a != b);
        { boolean x = a; x &= b; row("boolean x = " + l + "; x &= " + r + ";", x); }
        { boolean x = a; x |= b; row("boolean x = " + l + "; x |= " + r + ";", x); }
        { boolean x = a; x ^= b; row("boolean x = " + l + "; x ^= " + r + ";", x); }
        for (boolean c : TRUTHS) row(text(c) + " ? " + l + " : " + r, c ? a : b);
    }

    static void join(String a, String b) {
        String l = text(a), r = text(b);
        row(l + " + " + r, a + b);
        row("true ? " + l + " : " + r, TRUTHS[0] ? a : b);
        { String x = a; x += b; row("String x = " + l + "; x += " + r + ";", x); }
    }

    static void join(String a, int b) {
        String l = text(a), r = text(b);
        row(l + " + " + r, a + b);
        row(r + " + " + l, b + a);
        row(l + " + " + r + " + " + r, a + b + b);
        { String x = a; x += b; row("String x = " + l + "; x += " + r + ";", x); }
    }

    static void join(String a, long b) {
        String l = text(a), r = text(b);
        row(l + " + " + r, a + b);
        row(r + " + " + l, b + a);
        row(l + " + " + r + " + " + r, a + b + b);
        { String x = a; x += b; row("String x = " + l + "; x += " + r + ";", x); }
    }

    static void join(String a, char b) {
        String l = text(a), r = text(b);
        row(l + " + " + r, a + b);
        row(r + " + " + l, b + a);
        row(l + " + " + r + " + " + r, a + b + b);
        { String x = a; x += b; row("String x = " + l + "; x += " + r + ";", x); }
    }

    static void join(String a, byte b) {
        String l = text(a), r = text(b);
        row(l + " + " + r, a + b);
        row(r + " + " + l, b + a);
        row(l + " + " + r + " + " + r, a + b + b);
        { String x = a; x += b; row("String x = " + l + "; x += " + r + ";", x); }
    }

    static void join(String a, short b) {
        String l = text(a), r = text(b);
        row(l + " + " + r, a + b);
        row(r + " + " + l, b + a);
        row(l + " + " + r + " + " + r, a + b + b);
        { String x = a; x += b; row("String x = " + l + "; x += " + r + ";", x); }
    }

    static void join(String a, boolean b) {
        String l = text(a), r = text(b);
        row(l + " + " + r, a + b);
        row(r + " + " + l, b + a);
        row(l + " + " + r + " + " + r, a + b + b);
        { String x = a; x += b; row("String x = " + l + "; x += " + r + ";", x); }
    }

    static void literals() {
        row("0x7fffffff", 0x7fffffff);
        row("0xFFFFFFFF", 0xFFFFFFFF);
        row("0x8000_0000", 0x8000_0000);
        row("0xFFFFFFFFFFFFFFFFL", 0xFFFFFFFFFFFFFFFFL);
        row("0x1L", 0x1L);
        row("00", 00);
        row("017", 017);
        row("0777L", 0777L);
        row("0_17", 0_17);
        row("037777777777", 037777777777);
        row("0b101", 0b101);
        row("0B1111_0000", 0B1111_0000);
        row("0b11111111111111111111111111111111", 0b11111111111111111111111111111111);
        row("1_000_000", 1_000_000);
        row("2147483647", 2147483647);
        row("-2147483648", -2147483648);
        row("-9223372036854775808L", -9223372036854775808L);
        row("9223372036854775807l", 9223372036854775807l);
        row("'\\''", '\'');
        row("'\"'", '"');
        row("'\\n'", '\n');
        row("'\\r'", '\r');
        row("'\\t'", '\t');
        row("'\\b'", '\b');
        row("'\\f'", '\f');
        row("'\\s'", '\s');
        row("'\\0'", '\0');
        row("'\\7'", '\7');
        row("'\\47'", '\47');
        row("'\\377'", '\377');
        row("'\\\\'", '\\');
        row("\"\\60\\0601\\400x\\\"\\'\"", "\60\0601\400x\"\'");
        row("1 + 2 * 3 - 8 / 3 % 2", 1 + 2 * 3 - 8 / 3 % 2);
        row("1 << 2 + 1", 1 << 2 + 1);
        row("7 - 4 - 2", 7 - 4 - 2);
        row("(5 & 3) == 1 ? 10 : 20", (5 & 3) == 1 ? 10 : 20);
        row("'a' + 1 + \"b\" + 1 + 'a'", 'a' + 1 + "b" + 1 + 'a');
        row("1 + 2 + \"x\" + 1 + 2", 1 + 2 + "x" + 1 + 2);
        row("\"\" + 2147483647 + 1", "" + 2147483647 + 1);
        row("(byte) 200 + (short) 70000 + (char) -1", (byte) 200 + (short) 70000 + (char) -1);
        row("(int) 4294967297L", (int) 4294967297L);
        row("-(-2147483648)", -(-2147483648));
    }
}
