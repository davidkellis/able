package able.prog;

import java.lang.reflect.Field;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.List;

public final class GraphemeOracle {
    public static void main(String[] args) throws Exception {
        int cases = 0;
        for (String line : Files.readAllLines(Path.of(args[0]))) {
            if (line.startsWith("#")) continue;
            for (String test : line.split(";")) {
                if (test.isBlank()) continue;
                StringBuilder text = new StringBuilder();
                List<Integer> boundaries = new ArrayList<>();
                for (String token : test.strip().split("\\s+")) {
                    if (token.equals("÷")) boundaries.add(text.length());
                    else if (!token.equals("×")) text.appendCodePoint(Integer.parseInt(token, 16));
                }
                String s = text.toString();
                StrGraphemes cursor = new StrGraphemes(s);
                int count = boundaries.size() - 1;
                if (Graphemes.size(s, 0) != count) throw new AssertionError("count: " + test);
                for (int i = 0; i < count; i++) {
                    if (cursor.size() != count-i || cursor.size() != count-i) throw new AssertionError("remaining: " + test);
                    Object step = cursor.next();
                    Grapheme cluster = null;
                    for (Field field : step.getClass().getFields()) {
                        if (field.get(step) instanceof Grapheme value) cluster = value;
                    }
                    String expected = s.substring(boundaries.get(i), boundaries.get(i+1));
                    if (cluster == null || !expected.equals(cluster.text)) throw new AssertionError("cluster " + i + ": " + test);
                }
                if (cursor.size() != 0) throw new AssertionError("exhausted: " + test);
                cursor.next();cursor.close();
                if (cursor.size() != 0) throw new AssertionError("closed: " + test);
                cases++;
            }
        }
        StrGraphemes empty = new StrGraphemes("");
        if (empty.size() != 0) throw new AssertionError("empty");
        if (cases < 1000) throw new AssertionError("incomplete oracle");
        System.out.println("grapheme oracle passed " + cases + " cases");
    }
}
