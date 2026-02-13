package optionspattern

import (
	"reflect"
	"testing"
	"time"
)

func Test_newHttpClient(t *testing.T) {
	type args struct {
		options []HttpClientOption
	}

	tests := []struct {
		name string
		args args
		want *HttpClient
	}{
		{
			name: "Test_newHttpClient",
			args: args{
				options: []HttpClientOption{
					withRetries(3),
					withTimeout(5 * time.Second),
				},
			},
			want: &HttpClient{
				retries:   3,
				timeout:   5 * time.Second,
				insecure:  false,
				userAgent: "defaultAgent",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := newHttpClient(tt.args.options...); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("newHttpClient() = %v, want %v", got, tt.want)
			}
		})
	}
}
