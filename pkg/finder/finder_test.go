package finder

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func Test_extractEXIFData(t *testing.T) {
	type args struct {
		path string
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{"Test valid JPG", args{path: "../../testdata/exif-samples/jpg/Canon_40D.jpg"}, "../../testdata/exif-samples/jpg/Canon_40D.json", false},
		{"Test valid TIFF", args{path: "../../testdata/exif-samples/tiff/Arbitro.tiff"}, "../../testdata/exif-samples/tiff/Arbitro.json", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := extractEXIFData(tt.args.path)
			if (err != nil) != tt.wantErr {
				t.Errorf("extractEXIFData() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			want, err := os.ReadFile(tt.want)
			if err != nil {
				t.Errorf("extractEXIFData() golden record read error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			var gotMap, wantMap map[string]interface{}
			err = json.Unmarshal(got, &gotMap)
			err = json.Unmarshal(want, &wantMap)
			if !reflect.DeepEqual(gotMap, wantMap) {
				t.Errorf("extractEXIFData() got = %v, want %v", gotMap, wantMap)
			}
		})
	}
}
