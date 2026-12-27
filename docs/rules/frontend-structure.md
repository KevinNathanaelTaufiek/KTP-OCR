# Frontend folder structure: feature-based

Based on the "Feature-Based Structure" in https://github.com/balajidharma/react-folder-structures (this project uses Preact and TypeScript).

```
frontend/src/
  main.tsx              # mounts the app
  app.tsx               # picks the page (and layout); no feature logic
  style.css             # global styles
  features/<Feature>/
    pages/              # <Feature>Page.tsx, composes the feature's components
    components/         # UI used only by this feature
    hooks/              # state and logic of this feature, including its API calls
  layouts/              # page frames; their parts go in layouts/components/
  shared/
    components/         # generic UI used by two or more features
    hooks/
    utils/
```

## Rules

- New code goes in the feature it belongs to. A new feature is a new folder under `features/`.
- A feature does not import from another feature. Move what both need to `shared/`.
- `shared/` does not import from `features/` or `layouts/`.
- Move code to `shared/` only when a second feature needs it.
- Create a folder only when it has a file. No empty folders, and no `index.ts` re-export files.
- Name feature folders, components and pages in PascalCase (`Ktp`, `ImagePicker.tsx`, `KtpPage.tsx`). Name hooks `useXxx.ts`.
- Use relative imports.

Existing example: `frontend/src/features/Ktp/`.
