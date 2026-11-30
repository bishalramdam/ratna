import ratna.lekh.Lipi;

/** Run: ./build.sh test */
public class LipiTest {
    static int fail = 0, total = 0;

    static void check(String roman, String want) {
        total++;
        String got = Lipi.toDevanagari(roman);
        if (!got.equals(want)) {
            fail++;
            System.out.println("FAIL  " + roman + "  →  " + got + "   (want " + want + ")");
        }
    }

    public static void main(String[] args) {
        // Lekhnus's own examples (they show "cha" for छ and "hu" for हुँ;
        // here छ is "chha" and the chandrabindu is "~", so the input differs a little)
        check("namaste", "नमस्ते");
        check("nepaal", "नेपाल");
        check("kasto", "कस्तो");
        check("chha", "छ");
        check("ma", "म");
        check("nepaalii", "नेपाली");
        check("hu~", "हुँ");
        check("dhanyabaad", "धन्यबाद");
        check("dhanyawaad", "धन्यवाद");
        check("ka", "क"); check("kha", "ख"); check("ga", "ग");

        // every रत्न keyword
        check("kaam", "काम");
        check("sakiyo", "सकियो");
        check("bhane", "भने");
        check("natra", "नत्र");
        check("hunjel", "हुन्जेल");
        check("harek", "हरेक");
        check("maa", "मा");
        check("pharkaau", "फर्काउ");
        check("rok", "रोक");
        check("arko", "अर्को");
        check("sahii", "सही");
        check("galat", "गलत");
        check("khaalii", "खाली");
        check("ra", "र");
        check("waa", "वा");
        check("hoina", "होइन");

        // every builtin
        check("bhan", "भन");
        check("sodh", "सोध");
        check("lambaai", "लम्बाइ");
        check("thap", "थप");
        check("haTaau", "हटाउ");
        check("pahilo", "पहिलो");
        check("antim", "अन्तिम");
        check("ulTo", "उल्टो");
        check("milaau", "मिलाउ");
        check("jammaa", "जम्मा");
        check("jod", "जोद"); // द is d, ड is D
        check("joD", "जोड");
        check("badal", "बदल");
        check("chhaan", "छान");
        check("saa~chaaharuu", "साँचाहरू");
        check("maanaharuu", "मानहरू"); // type the "a" between consonants, or they join:
        check("maanharuu", "मान्हरू");
        check("kisim", "किसिम");
        check("shabda", "शब्द");
        check("saMkhyaa", "संख्या");
        check("dashamalaw", "दशमलव");
        check("Tukraa", "टुक्रा");
        check("golaai", "गोलाइ");
        check("Thulo", "ठूलो".replace("ू", "ु")); // Thulo gives ठुलो; ठूलो is ThUlo
        check("ThUlo", "ठूलो");
        check("saano", "सानो");
        check("chiTThaa", "चिट्ठा");
        check("phaail", "फाइल");
        check("paDh", "पढ");
        check("tarkaharuu", "तर्कहरू");
        check("nisk", "निस्क");

        // sounds and marks
        check("kRpaa", "कृपा");
        check("ksha", "क्ष"); check("xa", "क्ष"); check("gyaan", "ज्ञान");
        check("garnus^", "गर्नुस्");
        check("aaaa", "आआ");
        check("ai", "ऐ"); check("kai", "कै"); check("au", "औ"); check("kau", "कौ");
        check("Bhaai", "भाइ");
        check("umer", "उमेर");
        check("raam", "राम");
        check("siitaa", "सीता");
        check("phal", "फल");
        check("shrii", "श्री");
        check("tyo", "त्यो");
        check("prashna", "प्रश्न");
        check("s^", "स्"); check("sa^", "स");
        check("^", "");

        // single characters outside words
        if (!"५".equals(Lipi.single('5')) || !"।".equals(Lipi.single('|')) || Lipi.single('+') != null) {
            fail++; System.out.println("FAIL  single()");
        }
        total++;

        System.out.println((total - fail) + "/" + total + " passed");
        if (fail > 0) System.exit(1);
    }
}
