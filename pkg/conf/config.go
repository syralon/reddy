package conf

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path"
	"strings"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"sigs.k8s.io/yaml"
)

var ErrUnknownDriver = errors.New("unknown config driver")

var drivers = map[string]Builder{
	"":      LocalDriverBuilder,
	"local": LocalDriverBuilder,
}

func SetDriver(driver string, builder Builder) {
	drivers[driver] = builder
}

type options struct {
	driver string
	key    string
	script string
}

func (o *options) flags() {
	var flagSet *flag.FlagSet
	if len(os.Args) == 0 {
		flagSet = flag.NewFlagSet("", flag.ExitOnError)
	} else {
		flagSet = flag.NewFlagSet(os.Args[0], flag.ExitOnError)
	}
	flagSet.StringVar(&o.driver, "driver", "local", "config driver")
	flagSet.StringVar(&o.key, "key", "config.yaml", "config key")
	flagSet.StringVar(&o.script, "script", "", "config driver build script")
	_ = flagSet.Parse(os.Args[1:]) // Ignore errors; CommandLine is set for ExitOnError.
}

func getDriver(ctx context.Context) (Driver, string, error) {
	opt := &options{}
	opt.flags()
	builder, ok := drivers[opt.driver]
	if !ok {
		return nil, "", fmt.Errorf("%w: %s", ErrUnknownDriver, opt.driver)
	}
	driver, err := builder.Build(ctx, opt.script)
	if err != nil {
		return nil, "", err
	}
	return driver, opt.key, nil
}

func Read[T any](ctx context.Context) (*T, error) {
	driver, key, err := getDriver(ctx)
	if err != nil {
		return nil, err
	}

	content, err := driver.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	return unmarshal[T](key, content)
}

func Watch[T any](ctx context.Context, fn func(ctx context.Context, t *T) error) error {
	driver, key, err := getDriver(ctx)
	if err != nil {
		return err
	}
	return driver.Watch(ctx, key, func(ctx context.Context, key string, content []byte) error {
		t, err := unmarshal[T](key, content)
		if err != nil {
			return err
		}
		return fn(ctx, t)
	})
}

func unmarshal[T any](key string, content []byte) (*T, error) {
	var err error
	if ext := strings.ToLower(path.Ext(key)); ext != ".json" {
		content, err = yaml.YAMLToJSON(content)
	}
	if err != nil {
		return nil, err
	}
	t := new(T)
	if m, ok := any(t).(proto.Message); ok {
		err = protojson.Unmarshal(content, m)
	} else {
		err = json.Unmarshal(content, t)
	}
	if err != nil {
		return nil, err
	}
	if vv, ok := (any(t)).(interface{ Validate() error }); ok {
		return t, vv.Validate()
	}
	return t, nil
}
