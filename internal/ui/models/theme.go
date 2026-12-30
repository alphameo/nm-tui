package models

import "github.com/alphameo/lazynet/internal/ui/styles"

// theme holds the active styles. It is initialized once in [NewMainModel]
// before any model is constructed and treated as read-only afterwards.
var theme styles.Styles
