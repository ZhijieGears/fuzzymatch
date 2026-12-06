import java.io.*;
import java.nio.charset.StandardCharsets;
import java.util.StringTokenizer;

// findBestLongForm and the checks of extractAbbrPair and isValidShortForm, transcribed from Schwartz and Hearst's
// ExtractAbbrev.java (as in TeamCohen/MinorThird), with the contract's extension: every Han character, kana and
// Hangul syllable starts a word (the lines marked contract). Reads "short<TAB>long", prints the long form or nothing.
public class SH {
    static boolean unspaced(char c) { // contract
        Character.UnicodeScript s = Character.UnicodeScript.of(c);
        return s == Character.UnicodeScript.HAN || s == Character.UnicodeScript.HIRAGANA ||
               s == Character.UnicodeScript.KATAKANA || s == Character.UnicodeScript.HANGUL;
    }
    static String findBestLongForm(String shortForm, String longForm) {
        int sIndex = shortForm.length() - 1, lIndex = longForm.length() - 1, first = -1;
        for (; sIndex >= 0; sIndex--) {
            char currChar = Character.toLowerCase(shortForm.charAt(sIndex));
            if (!Character.isLetterOrDigit(currChar)) continue;
            while (((lIndex >= 0) && (Character.toLowerCase(longForm.charAt(lIndex)) != currChar)) ||
                   ((sIndex == 0) && (lIndex > 0) && (Character.isLetterOrDigit(longForm.charAt(lIndex - 1)))
                    && !unspaced(longForm.charAt(lIndex - 1)) && !unspaced(longForm.charAt(lIndex)))) // contract
                lIndex--;
            if (lIndex < 0) return null;
            first = lIndex; // contract
            lIndex--;
        }
        if (first >= 0 && unspaced(longForm.charAt(first))) return longForm.substring(first); // contract
        lIndex = longForm.lastIndexOf(" ", lIndex) + 1;
        return longForm.substring(lIndex);
    }
    static String pair(String shortForm, String longForm) {
        boolean letter = false;
        for (char c : shortForm.toCharArray()) letter |= Character.isLetter(c);
        if (shortForm.length() <= 1 || !letter || !Character.isLetterOrDigit(shortForm.charAt(0))) return null;
        String best = findBestLongForm(shortForm, longForm);
        if (best == null) return null;
        int longFormSize = new StringTokenizer(best, " \t\n\r\f-").countTokens();
        int shortFormSize = shortForm.length();
        for (int i = shortFormSize - 1; i >= 0; i--) if (!Character.isLetterOrDigit(shortForm.charAt(i))) shortFormSize--;
        if (best.length() < shortForm.length() || best.indexOf(shortForm + " ") > -1 || best.endsWith(shortForm) ||
            longFormSize > shortFormSize * 2 || longFormSize > shortFormSize + 5 || shortFormSize > 10) return null;
        return best;
    }
    public static void main(String[] args) throws Exception {
        BufferedReader in = new BufferedReader(new InputStreamReader(System.in, StandardCharsets.UTF_8));
        PrintStream out = new PrintStream(System.out, true, "UTF-8");
        String line;
        while ((line = in.readLine()) != null) {
            String[] p = line.split("\t", -1);
            String r = pair(p[0].trim(), p[1].trim());
            out.println(r == null ? "" : r);
        }
    }
}
