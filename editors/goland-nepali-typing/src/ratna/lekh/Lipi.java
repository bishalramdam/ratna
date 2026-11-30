package ratna.lekh;

import java.util.HashMap;
import java.util.Map;

/**
 * Romanized Nepali → Devanagari (लिपि = script), the way Lekhnus-style typing
 * works: "namaste" → "नमस्ते".
 *
 * <p>The input is read left to right, always taking the longest piece that
 * has a meaning (up to 3 letters: "chh" before "ch" before "c"). Then:
 *
 * <ul>
 *   <li>A consonant followed by another consonant joins with a halant:
 *       "st" → स्त.</li>
 *   <li>A consonant followed by a vowel takes that vowel's sign (मात्रा):
 *       "ki" → कि. "a" after a consonant adds nothing: "ka" → क.</li>
 *   <li>A vowel with no consonant before it is a full vowel letter:
 *       "i" → इ, so "hoina" → होइन.</li>
 *   <li>A consonant at the end keeps its built-in "a": "kaam" → काम.
 *       Add ^ for a half letter at the end: "garnus^" → गर्नुस्.</li>
 * </ul>
 */
public final class Lipi {
    private Lipi() {}

    private static final String HALANT = "्";

    private static final Map<String, String> CONSONANTS = new HashMap<>();
    private static final Map<String, String[]> VOWELS = new HashMap<>(); // {full letter, sign}
    private static final Map<String, String> MARKS = new HashMap<>();

    private static void c(String roman, String deva) { CONSONANTS.put(roman, deva); }
    private static void v(String roman, String full, String sign) { VOWELS.put(roman, new String[]{full, sign}); }

    static {
        c("ksh", "क्ष"); c("x", "क्ष"); c("gy", "ज्ञ");
        c("k", "क"); c("kh", "ख"); c("g", "ग"); c("gh", "घ"); c("NG", "ङ");
        c("c", "च"); c("ch", "च"); c("chh", "छ"); c("j", "ज"); c("jh", "झ"); c("NY", "ञ");
        c("T", "ट"); c("Th", "ठ"); c("D", "ड"); c("Dh", "ढ"); c("N", "ण");
        c("t", "त"); c("th", "थ"); c("d", "द"); c("dh", "ध"); c("n", "न");
        c("p", "प"); c("ph", "फ"); c("f", "फ"); c("b", "ब"); c("bh", "भ"); c("m", "म");
        c("y", "य"); c("r", "र"); c("l", "ल"); c("w", "व"); c("v", "व");
        c("sh", "श"); c("Sh", "ष"); c("s", "स"); c("h", "ह");
        c("q", "क"); c("z", "ज");

        v("a", "अ", "");
        v("aa", "आ", "ा"); v("A", "आ", "ा");
        v("i", "इ", "ि");
        v("ii", "ई", "ी"); v("ee", "ई", "ी"); v("I", "ई", "ी");
        v("u", "उ", "ु");
        v("uu", "ऊ", "ू"); v("oo", "ऊ", "ू"); v("U", "ऊ", "ू");
        v("e", "ए", "े"); v("ai", "ऐ", "ै");
        v("o", "ओ", "ो"); v("au", "औ", "ौ");
        v("R", "ऋ", "ृ");

        MARKS.put("M", "ं");   // अनुस्वार:   saMkhyaa → संख्या
        MARKS.put("~", "ँ");   // चन्द्रबिन्दु: saa~chaa → साँचा
        MARKS.put("H", "ः");   // विसर्ग
    }

    /** Can this typed character be part of a romanized word? */
    public static boolean isRomanChar(char ch) {
        return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '~' || ch == '^';
    }

    /** A character typed outside a word that still changes: digits and "|". */
    public static String single(char ch) {
        if (ch >= '0' && ch <= '9') return String.valueOf((char) ('०' + (ch - '0')));
        if (ch == '|') return "।";
        return null;
    }

    public static String toDevanagari(String roman) {
        StringBuilder out = new StringBuilder();
        boolean afterConsonant = false;
        int i = 0;
        while (i < roman.length()) {
            String piece = null;
            String kind = null;
            // Longest match first. If an upper-case letter means nothing on its
            // own ("B", "Kh"), read it as lower case.
            for (int len = Math.min(3, roman.length() - i); len >= 1 && piece == null; len--) {
                String s = roman.substring(i, i + len);
                for (String t : new String[]{s, lowerFirst(s)}) {
                    if (CONSONANTS.containsKey(t)) { piece = t; kind = "c"; }
                    else if (VOWELS.containsKey(t)) { piece = t; kind = "v"; }
                    else if (MARKS.containsKey(t)) { piece = t; kind = "m"; }
                    if (piece != null) { i += len; break; }
                }
            }
            if (piece == null) {
                char ch = roman.charAt(i++);
                if (ch == '^') {                  // force a half letter: स्
                    if (afterConsonant) out.append(HALANT);
                } else {
                    out.append(ch);
                }
                afterConsonant = false;
                continue;
            }
            switch (kind) {
                case "c" -> {
                    if (afterConsonant) out.append(HALANT);   // स + त → स्त
                    out.append(CONSONANTS.get(piece));
                    afterConsonant = true;
                }
                case "v" -> {
                    String[] vw = VOWELS.get(piece);
                    out.append(afterConsonant ? vw[1] : vw[0]);
                    afterConsonant = false;
                }
                default -> {
                    out.append(MARKS.get(piece));
                    afterConsonant = false;
                }
            }
        }
        return out.toString();
    }

    private static String lowerFirst(String s) {
        return Character.toLowerCase(s.charAt(0)) + s.substring(1);
    }
}
