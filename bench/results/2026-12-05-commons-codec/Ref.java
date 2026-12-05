import java.io.*;
import java.nio.charset.StandardCharsets;
import org.apache.commons.codec.language.*;

// Reads "algorithm<TAB>value" lines, prints the codes of Apache Commons Codec separated by tabs.
public class Ref {
    public static void main(String[] args) throws Exception {
        BufferedReader in = new BufferedReader(new InputStreamReader(System.in, StandardCharsets.UTF_8));
        PrintStream out = new PrintStream(System.out, true, "UTF-8");
        String line;
        while ((line = in.readLine()) != null) {
            String[] p = line.split("\t", -1);
            String a = p[0], v = p[1];
            String r;
            switch (a) {
                case "soundex": r = new Soundex().encode(v); break;
                case "refined_soundex": r = new RefinedSoundex().encode(v); break;
                case "metaphone": r = new Metaphone().encode(v); break;
                case "double_metaphone": {
                    DoubleMetaphone d = new DoubleMetaphone();
                    String pr = d.doubleMetaphone(v, false), al = d.doubleMetaphone(v, true);
                    r = (pr == null ? "" : pr) + "\t" + (al == null ? "" : al);
                    break;
                }
                case "nysiis": r = new Nysiis().encode(v); break;
                case "match_rating": r = new MatchRatingApproachEncoder().encode(v); break;
                case "cologne": r = new ColognePhonetic().encode(v); break;
                case "caverphone2": r = new Caverphone2().encode(v); break;
                case "daitch_mokotoff": r = new DaitchMokotoffSoundex().soundex(v).replace('|', '\t'); break;
                default: throw new IllegalArgumentException(a);
            }
            out.println(r);
        }
    }
}
