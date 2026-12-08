# Feluqa Panels UI

React 19 and Tailwind CSS v4 UI foundations for Feluqa panels. The catalog is divided into `src/primitives`, `src/composites`, `src/layouts`, and `src/styles`.

The primitives use Radix UI for accessible interaction and expose a single package entry point:

```tsx
import { Button, Card, Input, PanelShell } from '@feluqa/panels-ui'
```

The site-wide website layout is Go `html/template`, registered by `feluqa.Run` as `feluqa::layouts.website`. React's `PanelShell` is only for interactive panels.

The Go package in this directory declares its React entry through Feluqa's
view registry. Feluqa owns the TypeScript and Vite build configuration under
`frontend/`; this package contains only its sources and dependency manifest.
Install the package's frontend dependencies, then run `laravel frontend:build`
from the host application.
