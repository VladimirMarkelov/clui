package clui

import "testing"

func TestLabelAutoSizeIgnoresColorTags(t *testing.T) {
	const title = "A<t:red>é<t:><b:green>B<b:>"
	label := CreateLabel(nil, AutoSize, AutoSize, title, Fixed)
	if w, h := label.Size(); w != 3 || h != 1 {
		t.Errorf("got size %dx%d, want 3x1", w, h)
	}
	if label.Title() != title {
		t.Errorf("color tags lost from title: %q", label.Title())
	}
}
