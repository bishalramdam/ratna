package ratna.lekh;

import com.intellij.ide.util.PropertiesComponent;
import com.intellij.openapi.editor.Document;
import com.intellij.openapi.editor.Editor;
import com.intellij.openapi.editor.ScrollType;
import com.intellij.openapi.fileEditor.FileDocumentManager;
import com.intellij.openapi.util.Key;
import com.intellij.openapi.util.TextRange;
import com.intellij.openapi.vfs.VirtualFile;

/**
 * The word being typed right now. We remember its English letters, and each
 * new key re-converts the whole word, so "s" → स, "st" → स्त, "ste" → स्ते.
 */
final class Typing {
    private Typing() {}

    private static final String ON_KEY = "ratna.nepali.typing.on";
    private static final Key<Word> WORD = Key.create("ratna.nepali.word");

    static final class Word {
        final int start;                              // where the word begins in the document
        final StringBuilder roman = new StringBuilder();
        String shown = "";                            // the Devanagari now in the document
        Word(int start) { this.start = start; }
    }

    static boolean isOn() { return PropertiesComponent.getInstance().getBoolean(ON_KEY, true); }

    static void setOn(boolean on) { PropertiesComponent.getInstance().setValue(ON_KEY, on, true); }

    /** Nepali typing works only in .ra files, and only while it is switched on. */
    static boolean applies(Editor editor) {
        if (!isOn() || editor.isViewer()) return false;
        VirtualFile file = FileDocumentManager.getInstance().getFile(editor.getDocument());
        return file != null && file.getName().endsWith(".ra");
    }

    /** The word still being typed at the caret, or null if the caret moved away or the text changed. */
    static Word current(Editor editor) {
        Word w = editor.getUserData(WORD);
        if (w == null) return null;
        Document doc = editor.getDocument();
        int end = w.start + w.shown.length();
        if (editor.getCaretModel().getOffset() != end || end > doc.getTextLength()
                || !doc.getText(new TextRange(w.start, end)).equals(w.shown)) {
            reset(editor);
            return null;
        }
        return w;
    }

    static Word start(Editor editor) {
        Word w = new Word(editor.getCaretModel().getOffset());
        editor.putUserData(WORD, w);
        return w;
    }

    static void reset(Editor editor) { editor.putUserData(WORD, null); }

    /** Put the Devanagari for the word's letters into the document, replacing the old version. */
    static void redraw(Editor editor, Word w) {
        String next = Lipi.toDevanagari(w.roman.toString());
        editor.getDocument().replaceString(w.start, w.start + w.shown.length(), next);
        w.shown = next;
        editor.getCaretModel().moveToOffset(w.start + next.length());
        editor.getScrollingModel().scrollToCaret(ScrollType.RELATIVE);
        if (w.roman.length() == 0) reset(editor);
    }
}
