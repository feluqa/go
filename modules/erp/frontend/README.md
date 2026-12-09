ERP-owned frontend source for the optional `erp` module. Keep reusable ERP components under
`components/`, route pages under `pages/`, hooks under `hooks/`, and styles under `styles/`.
Pages are discovered when the app enables `modules: ["erp"]`; Vite follows their imports, and
the npm package prepack includes this whole directory. No ERP frontend source belongs in the
shared `frontend/src` tree.
