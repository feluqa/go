// Package media defines media-library configuration, remote URL import, and
// image-variant regeneration. Its images, uploads, and library subpackages own
// the related operations; library owns folder persistence and hierarchy policy.
// Provider registers the package-owned database migrations with Laravel;
// feluqa.Run installs it so the host's normal migration command runs them.
package media
