CRM-owned frontend source for the optional `crm` module. Keep reusable CRM components under
`components/`, route pages under `pages/`, hooks under `hooks/`, and styles under `styles/`.
Pages are discovered when the app enables `modules: ["crm"]`; Vite follows their imports, and
the npm package prepack includes this whole directory. No CRM frontend source belongs in the
shared `frontend/src` tree.
