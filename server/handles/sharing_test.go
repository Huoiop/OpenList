package handles

import (
	"testing"

	"github.com/OpenListTeam/OpenList/v4/internal/model"
	"github.com/OpenListTeam/OpenList/v4/pkg/utils"
)

func TestSharingRelatedSelection(t *testing.T) {
	video := &model.Object{Name: "S01E01.mp4", Size: 100}
	objs := []model.Obj{
		video,
		&model.Object{Name: "S01E01.xml", Size: 11},
		&model.Object{Name: "S01E01.ass", Size: 12},
		&model.Object{Name: "S01E01.en.srt", Size: 13},
		&model.Object{Name: "other.xml", Size: 14},
		&model.Object{Name: "S01E02.mp4", Size: 15},
	}

	resp := toSharingRelatedResp(filterRelated(objs, video))
	want := []string{"S01E01.xml", "S01E01.ass", "S01E01.en.srt"}
	if len(resp) != len(want) {
		t.Fatalf("related count = %d (%+v), want %d", len(resp), resp, len(want))
	}
	for i, name := range want {
		if resp[i].Name != name {
			t.Errorf("related[%d].Name = %q, want %q", i, resp[i].Name, name)
		}
		if resp[i].Sign != "" {
			t.Errorf("related[%d].Sign = %q, want empty for shared responses", i, resp[i].Sign)
		}
		if resp[i].IsDir {
			t.Errorf("related[%d] should not be a directory", i)
		}
		if resp[i].Type != utils.GetObjType(name, false) {
			t.Errorf("related[%d].Type = %d, want %d", i, resp[i].Type, utils.GetObjType(name, false))
		}
	}
}

func TestToSharingRelatedRespEmpty(t *testing.T) {
	if resp := toSharingRelatedResp(nil); resp != nil {
		t.Fatalf("expected nil for empty input, got %+v", resp)
	}
}
