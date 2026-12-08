# Feluqa Panels UI

React 19 and Tailwind CSS v4 UI foundations for Feluqa panels. The catalog is divided into `src/primitives`, `src/composites`, `src/layouts`, and `src/styles`.

The primitives use Radix UI for accessible interaction and expose a single package entry point:

```tsx
import { Button, Card, Input, PanelShell } from '@feluqa/panels-ui'
```

The site-wide website layout is Go `html/template`, registered by `feluqa.Run` as `feluqa::layouts.website`. React's `PanelShell` is only for interactive panels.

The Go package in this directory declares its React entry to Feluqa's view
registry. The shared TypeScript settings and Vite library defaults live under
`view/frontend`; this package keeps the React and Tailwind plugins and its
dependency manifest. Build from this directory with `pnpm install` and
`pnpm build`.
