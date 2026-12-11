package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/yetone/magpie/internal/aihub"
)

const aihubSetupUsage = `usage: AiHub-cli.exe setup [--discover] [--url <API root>] [--key-env <name>]
       AiHub-cli.exe setup --strong <id> --fast <id> [--classifier <id>]

--discover lists the pool's models without changing settings.
--key-env defaults to AIHUB_BYOK_KEY; the key is never a command-line argument.
--url defaults to http://127.0.0.1:61702/byok.
`

func aihubSetup(args []string) error {
	flags := flag.NewFlagSet("aihub setup", flag.ContinueOnError)
	flags.Usage = func() { fmt.Fprint(flags.Output(), aihubSetupUsage) }
	var in aihub.Setup
	flags.StringVar(&in.URL, "url", "http://127.0.0.1:61702/byok", "Cursor BYOK external API root")
	flags.StringVar(&in.Strong, "strong", "", "capable model ID from the pool")
	flags.StringVar(&in.Fast, "fast", "", "economical model ID from the pool")
	flags.StringVar(&in.Classifier, "classifier", "", "classifier model; defaults to fast")
	keyEnv := flags.String("key-env", "AIHUB_BYOK_KEY", "environment variable holding the pool key")
	discover := flags.Bool("discover", false, "list models without changing settings")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("setup takes flags only: nothing was changed\n\n" + aihubSetupUsage)
	}
	in.Key = os.Getenv(*keyEnv)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var pool aihub.Pool
	var err error
	if *discover {
		pool, err = aihub.Discover(ctx, in)
	} else {
		pool, err = aihub.Connect(ctx, in)
	}
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(pool)
}
