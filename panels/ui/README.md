# Feluqa Panels UI

React 19 and Tailwind CSS v4 UI foundations for Feluqa panels. The catalog is divided into `primitives`, `composites`, `layouts`, and `styles`.

The primitives use Radix UI for accessible interaction and expose a single package entry point:

```tsx
import { Button, Card, Input, PanelShell } from '@feluqa/panels-ui'
```

The application and simple-page layouts are Go `html/template`, registered by `feluqa.Run` as `feluqa::layouts.app-layout` and `feluqa::layouts.simple-page`. React's `PanelShell` is only for interactive panels.

The Go package in this directory declares its React sources through Feluqa's
view registry. Source folders live directly here; Feluqa generates the package
entry point and owns TypeScript and Vite configuration under `frontend/`.
Install this package's frontend dependencies, then run
`laravel frontend:build` from the host application.
