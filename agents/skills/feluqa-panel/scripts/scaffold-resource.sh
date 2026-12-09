#!/usr/bin/env bash
set -euo pipefail

usage() {
  printf 'Usage: %s <singular_snake> <plural_snake> [panel_id]\n' "$0" >&2
  printf 'Example: %s invoice invoices staff\n' "$0" >&2
}

if (( $# < 2 || $# > 3 )); then
  usage
  exit 2
fi

singular=$1
plural=$2
panel_id=${3:-staff}

valid_name() {
  [[ $1 =~ ^[a-z][a-z0-9]*(_[a-z0-9]+)*$ ]]
}
for name in "$singular" "$plural" "$panel_id"; do
  if ! valid_name "$name"; then
    printf 'Error: %q must be lowercase snake_case and start with a letter.\n' "$name" >&2
    exit 2
  fi
done

if [[ ! -f go.mod ]]; then
  printf 'Error: go.mod not found. Run this command from the application module root.\n' >&2
  exit 1
fi

module_path=$(awk '$1 == "module" { print $2; exit }' go.mod)
if [[ -z $module_path ]]; then
  printf 'Error: could not read module path from go.mod.\n' >&2
  exit 1
fi

resource_dir="panels/resources/$plural"
provider_file="panels/providers/${panel_id}_panel.go"
if [[ -e $resource_dir ]]; then
  printf 'Error: %s already exists.\n' "$resource_dir" >&2
  exit 1
fi

pascal() {
  awk -F_ '{ for (i = 1; i <= NF; i++) { $i = toupper(substr($i, 1, 1)) substr($i, 2) } } 1' OFS='' <<< "$1"
}
singular_pascal=$(pascal "$singular")
plural_pascal=$(pascal "$plural")
panel_pascal=$(pascal "$panel_id")

mkdir -p "$resource_dir"/{actions,pages,relation_managers,schemas,tables,widgets} panels/providers

write_stub() {
  local file=$1 package=$2 comment=$3
  cat > "$file" <<GO
// Package $package contains $comment.
package $package
GO
}

write_stub "$resource_dir/${singular}_resource.go" "$plural" "the $plural resource composition"
write_stub "$resource_dir/policy.go" "$plural" "access policy for $plural"
write_stub "$resource_dir/actions/create_${singular}.go" actions "create $singular actions"
write_stub "$resource_dir/actions/update_${singular}.go" actions "update $singular actions"
write_stub "$resource_dir/actions/delete_${singular}.go" actions "delete $singular actions"
write_stub "$resource_dir/pages/list_${plural}.go" pages "list pages for $plural"
write_stub "$resource_dir/pages/create_${singular}.go" pages "create pages for $singular"
write_stub "$resource_dir/pages/edit_${singular}.go" pages "edit pages for $singular"
write_stub "$resource_dir/pages/view_${singular}.go" pages "view pages for $singular"
write_stub "$resource_dir/schemas/${singular}_form.go" schemas "form schemas for $singular"
write_stub "$resource_dir/schemas/${singular}_infolist.go" schemas "read-only schemas for $singular"
write_stub "$resource_dir/tables/${plural}_table.go" tables "tables for $plural"
write_stub "$resource_dir/widgets/${singular}_stats.go" widgets "widgets for $plural"

if [[ ! -e $provider_file ]]; then
  cat > "$provider_file" <<GO
// Package providers defines the $panel_id panel provider.
package providers

// ${panel_id}Panel is the provider entry point for the $panel_id panel.
// Wire it using the installed Feluqa panel API after reviewing go doc.
// Resource package: ${module_path}/panels/resources/${plural}
func ${panel_pascal}Panel() {
	// TODO: return and configure the installed panel.Panel type.
}
GO
  printf 'Created provider stub: %s\n' "$provider_file"
else
  printf 'Provider already exists; left unchanged: %s\n' "$provider_file"
fi

printf 'Scaffolded %s (%s) at %s. Generated files are package stubs; implement against the installed API.\n' "$plural_pascal" "$singular_pascal" "$resource_dir"
