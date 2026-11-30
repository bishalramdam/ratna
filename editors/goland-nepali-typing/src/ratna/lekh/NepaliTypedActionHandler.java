package ratna.lekh;

import com.intellij.codeInsight.AutoPopupController;
import com.intellij.codeInsight.lookup.LookupManager;
import com.intellij.openapi.actionSystem.DataContext;
import com.intellij.openapi.application.ApplicationManager;
import com.intellij.openapi.editor.Editor;
import com.intellij.openapi.editor.SelectionModel;
import com.intellij.openapi.editor.actionSystem.TypedActionHandler;
import com.intellij.openapi.project.Project;
import org.jetbrains.annotations.NotNull;

/**
 * Turns typed English letters into Nepali as you type, like lekhnus.com.
 *
 * <p>Every typed key goes through a chain of handlers. The completion popup has
 * one: while the popup is open it types the plain letter itself, so a handler
 * further down never sees the key. That's why "ko" came out as "कo". This
 * handler is registered in front of the popup (plugin.xml: order="after lookup"),
 * so it sees every key first. After converting, it hides the old popup and asks
 * for a new one, so completion still suggests words for the Nepali text.
 */
public final class NepaliTypedActionHandler implements TypedActionHandler {
    private final TypedActionHandler next;

    public NepaliTypedActionHandler(TypedActionHandler originalHandler) {
        this.next = originalHandler;
    }

    @Override
    public void execute(@NotNull Editor editor, char c, @NotNull DataContext dataContext) {
        boolean roman = Lipi.isRomanChar(c);
        String single = roman ? null : Lipi.single(c);
        if (!Typing.applies(editor) || editor.getCaretModel().getCaretCount() > 1
                || (!roman && single == null)) {
            if (Typing.applies(editor)) Typing.reset(editor);   // a space, symbol ... ends the word
            next.execute(editor, c, dataContext);
            return;
        }

        Project project = editor.getProject();
        if (project != null) LookupManager.getInstance(project).hideActiveLookup();

        ApplicationManager.getApplication().runWriteAction(() -> {
            if (roman) {
                Typing.Word w = deleteSelection(editor) ? null : Typing.current(editor);
                if (w == null) w = Typing.start(editor);
                w.roman.append(c);
                Typing.redraw(editor, w);
            } else {                                   // digits → ०-९, | → ।
                Typing.reset(editor);
                deleteSelection(editor);
                int at = editor.getCaretModel().getOffset();
                editor.getDocument().insertString(at, single);
                editor.getCaretModel().moveToOffset(at + single.length());
            }
        });

        if (roman && project != null) AutoPopupController.getInstance(project).scheduleAutoPopup(editor);
    }

    /** Typing over a selection replaces it. Returns true if there was one. */
    private static boolean deleteSelection(Editor editor) {
        SelectionModel sel = editor.getSelectionModel();
        if (!sel.hasSelection()) return false;
        int start = sel.getSelectionStart();
        editor.getDocument().deleteString(start, sel.getSelectionEnd());
        sel.removeSelection();
        editor.getCaretModel().moveToOffset(start);
        return true;
    }
}
