package paths

import (
    "path/filepath"
)

type Paths struct {
    Config string
    DB     string
}

func New(root string) (Paths, error) {
    root, err := filepath.Abs(root)
    if err != nil {
        return Paths{}, err
    }

    return Paths{
        Config: filepath.Join(root, "config.yaml"),
        DB:     filepath.Join(root, "data", "data.db"),
    }, nil
}
