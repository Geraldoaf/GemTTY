package app

import (
	"gemtty/internal/layout"
	"testing"

	rl "gemtty/internal/gfx"
)

func TestComputeSplitDropZoneAndPreviewRect(t *testing.T) {
	rect := rl.NewRectangle(100, 50, 400, 200)

	cases := []struct {
		name     string
		pos      rl.Vector2
		wantZone splitDropZone
		wantRect rl.Rectangle
	}{
		{
			name:     "left",
			pos:      rl.NewVector2(120, 150),
			wantZone: dropZoneLeft,
			wantRect: rl.NewRectangle(100, 50, 200, 200),
		},
		{
			name:     "right",
			pos:      rl.NewVector2(480, 150),
			wantZone: dropZoneRight,
			wantRect: rl.NewRectangle(300, 50, 200, 200),
		},
		{
			name:     "top",
			pos:      rl.NewVector2(300, 60),
			wantZone: dropZoneTop,
			wantRect: rl.NewRectangle(100, 50, 400, 100),
		},
		{
			name:     "bottom",
			pos:      rl.NewVector2(300, 240),
			wantZone: dropZoneBottom,
			wantRect: rl.NewRectangle(100, 150, 400, 100),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotZone := computeSplitDropZone(rect, tc.pos)
			if gotZone != tc.wantZone {
				t.Fatalf("computeSplitDropZone(%v) = %v, want %v", tc.pos, gotZone, tc.wantZone)
			}
			gotRect := dropZonePreviewRect(rect, gotZone)
			if gotRect != tc.wantRect {
				t.Fatalf("dropZonePreviewRect(%v) = %+v, want %+v", gotZone, gotRect, tc.wantRect)
			}
		})
	}
}

func TestSplitInsertOnSide(t *testing.T) {
	t.Run("left inserts before target on vertical axis", func(t *testing.T) {
		root, ok := splitInsertOnSide(layout.NewLeaf(1), 1, 2, dropZoneLeft)
		if !ok || root.Axis != layout.AxisVertical || root.First.PaneID != 2 || root.Second.PaneID != 1 {
			t.Fatalf("unexpected left split tree: ok=%v axis=%v first=%v second=%v", ok, root.Axis, root.First, root.Second)
		}
	})

	t.Run("right inserts after target on vertical axis", func(t *testing.T) {
		root, ok := splitInsertOnSide(layout.NewLeaf(1), 1, 2, dropZoneRight)
		if !ok || root.Axis != layout.AxisVertical || root.First.PaneID != 1 || root.Second.PaneID != 2 {
			t.Fatalf("unexpected right split tree: ok=%v axis=%v first=%v second=%v", ok, root.Axis, root.First, root.Second)
		}
	})

	t.Run("top inserts before target on horizontal axis", func(t *testing.T) {
		root, ok := splitInsertOnSide(layout.NewLeaf(1), 1, 2, dropZoneTop)
		if !ok || root.Axis != layout.AxisHorizontal || root.First.PaneID != 2 || root.Second.PaneID != 1 {
			t.Fatalf("unexpected top split tree: ok=%v axis=%v first=%v second=%v", ok, root.Axis, root.First, root.Second)
		}
	})

	t.Run("bottom inserts after target on horizontal axis", func(t *testing.T) {
		root, ok := splitInsertOnSide(layout.NewLeaf(1), 1, 2, dropZoneBottom)
		if !ok || root.Axis != layout.AxisHorizontal || root.First.PaneID != 1 || root.Second.PaneID != 2 {
			t.Fatalf("unexpected bottom split tree: ok=%v axis=%v first=%v second=%v", ok, root.Axis, root.First, root.Second)
		}
	})
}
