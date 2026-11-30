package ratna.lekh;

import com.intellij.openapi.actionSystem.DataContext;
import com.intellij.openapi.application.ApplicationManager;
import com.intellij.openapi.editor.Caret;
import com.intellij.openapi.editor.Editor;
import com.intellij.openapi.editor.actionSystem.EditorActionHandler;
import org.jetbrains.annotations.NotNull;
import org.jetbrains.annotations.Nullable;

/**
 * Backspace inside a word that is still being typed removes the last English
 * letter and converts again: "namast" (नमस्त) → "namas" (नमस), not नमस्.
 * Everywhere else, Backspace works as usual.
 */
public final class NepaliBackspaceHandler extends EditorActionHandler {
    private final EditorActionHandler original;

    public NepaliBackspaceHandler(EditorActionHandler original) {
        this.original = original;
    }

    @Override
    protected boolean isEnabledForCaret(@NotNull Editor editor, @NotNull Caret caret, DataContext dataContext) {
        return original.isEnabled(editor, caret, dataContext);
    }

    @Override
    protected void doExecute(@NotNull Editor editor, @Nullable Caret caret, DataContext dataContext) {
        Typing.Word w = null;
        if (Typing.applies(editor) && editor.getCaretModel().getCaretCount() == 1
                && !editor.getSelectionModel().hasSelection()) {
            w = Typing.current(editor);
        }
        if (w == null || w.roman.length() == 0) {
            Typing.reset(editor);
            original.execute(editor, caret, dataContext);
            return;
        }
        Typing.Word word = w;
        ApplicationManager.getApplication().runWriteAction(() -> {
            word.roman.setLength(word.roman.length() - 1);
            Typing.redraw(editor, word);
        });
    }
}
