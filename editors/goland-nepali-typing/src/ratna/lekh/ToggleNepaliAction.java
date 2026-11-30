package ratna.lekh;

import com.intellij.codeInsight.hint.HintManager;
import com.intellij.openapi.actionSystem.ActionUpdateThread;
import com.intellij.openapi.actionSystem.AnActionEvent;
import com.intellij.openapi.actionSystem.CommonDataKeys;
import com.intellij.openapi.actionSystem.ToggleAction;
import com.intellij.openapi.editor.Editor;
import com.intellij.openapi.project.DumbAware;
import org.jetbrains.annotations.NotNull;

/** ⌃⌥K: switch between Nepali and English typing in .ra files. */
public final class ToggleNepaliAction extends ToggleAction implements DumbAware {

    @Override
    public boolean isSelected(@NotNull AnActionEvent e) {
        return Typing.isOn();
    }

    @Override
    public void setSelected(@NotNull AnActionEvent e, boolean on) {
        Typing.setOn(on);
        Editor editor = e.getData(CommonDataKeys.EDITOR);
        if (editor != null) {
            Typing.reset(editor);
            HintManager.getInstance().showInformationHint(editor,
                    on ? "नेपाली टाइपिङ खुला: namaste → नमस्ते   (⌃⌥K: English)"
                       : "English typing   (⌃⌥K: नेपाली)");
        }
    }

    @Override
    public @NotNull ActionUpdateThread getActionUpdateThread() {
        return ActionUpdateThread.BGT;
    }
}
