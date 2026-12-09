# Feluqa UI

Shared React 19 and Tailwind CSS v4 UI foundations for Feluqa language implementations. The
catalog is divided into `primitives`, `composites`, `layouts`, and `styles` and uses UI SDK for
accessible interaction patterns.

Import the shared controls from the frontend package:

```tsx
import { Button, Card, Input, PanelShell } from '@feluqa/frontend/ui'
```

Interactive application surfaces use React and Inertia. Simple content sites can render HTML
with their language's native template system; those sites do not need to load this UI runtime.
