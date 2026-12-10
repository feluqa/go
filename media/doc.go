// Package media defines media-library configuration, crop-option validation,
// remote URL import, ingestion and image-variant regeneration. Its images, uploads, and library
// subpackages own related operations; library owns listing, folder persistence,
// and hierarchy policy. Panel owns only the HTTP adapter for these contracts.
// Provider registers the package-owned database migrations with Laravel;
// feluqa.Run installs it so the host's normal migration command runs them.
package media
