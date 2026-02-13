package optionspattern

import (
	"reflect"
	"testing"
)

func TestNewServerWithHost(t *testing.T) {
	type args struct {
		host string
	}

	tests := []struct {
		name string
		args args
		want *Server
	}{
		{
			name: "TestNewServerWithHost",
			args: args{host: "127.0.0.1"},
			want: &Server{
				host: "127.0.0.1",
				port: 80,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := newServer(WithHost(tt.args.host)); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("WithHost() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewServerWithPort(t *testing.T) {
	type args struct {
		port int
	}
	tests := []struct {
		name string
		args args
		want *Server
	}{
		{
			name: "TestNewServerWithPort",
			args: args{port: 99},
			want: &Server{
				host: "localhost",
				port: 99,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := newServer(WithPort(tt.args.port)); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("WithPort() = %v, want %v", got, tt.want)
			}
		})
	}
}
