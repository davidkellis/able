package able.prog;

/** Cold inspection of compiler-owned call metadata, before any binding. */
final class PolyArguments {
    private PolyArguments() {}

    static boolean inferredWithoutLiterals(String body) {
        if (field(body,"types") >= 0) return false;
        int start = field(body,"literals");
        if (start < 0) return true;
        if (body.charAt(start) != '[') return false;
        for (int i=start+1; i<body.length(); i++) {
            char c=body.charAt(i);
            if (c==']') return true;
            if (c!='"' && c!=',' && !Character.isWhitespace(c)) return false;
        }
        return false;
    }

    // Ignore nested type graphs and quoted strings when locating a root field.
    private static int field(String body, String name) {
        int depth=0;
        for (int i=0; i<body.length(); i++) {
            char c=body.charAt(i);
            if (c=='"') {
                int start=++i;
                while (i<body.length() && body.charAt(i)!='"') {
                    if (body.charAt(i)=='\\') i++;
                    i++;
                }
                int after=i+1;
                while (after<body.length() && Character.isWhitespace(body.charAt(after))) after++;
                if (depth==1 && i-start==name.length() && body.regionMatches(start,name,0,name.length())
                        && after<body.length() && body.charAt(after)==':') {
                    do { after++; } while (after<body.length() && Character.isWhitespace(body.charAt(after)));
                    return after<body.length() ? after : -1;
                }
            } else if (c=='{' || c=='[') depth++;
            else if (c=='}' || c==']') depth--;
        }
        return -1;
    }
}
