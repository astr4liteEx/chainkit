# shellcheck shell=bash
# Sourced by chainkit's shared release and install scripts.
# shellcheck disable=SC2034
package_name=__TOOL__
# shellcheck disable=SC2034
package_builds=("bin/__TOOL__=./cmd/__TOOL__")
# shellcheck disable=SC2034
package_version_var=__MODULE__/internal/app.Version
# shellcheck disable=SC2034
package_strip_v=1
# shellcheck disable=SC2034
package_files=("README.md=README.md")
