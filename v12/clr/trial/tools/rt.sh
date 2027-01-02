# on asusrog: compiles the runtime and the writer alone, and prints their errors
cd /var/tmp/able-work/agents/net; rm -rf rtcheck; cp -r able/v12/interpreters/go/pkg/clr/dotnet rtcheck; export DOTNET_ROOT=/var/tmp/able-work/dotnet DOTNET_CLI_TELEMETRY_OPTOUT=1
if $DOTNET_ROOT/dotnet build -c Release --disable-build-servers -p:NuGetAudit=false rtcheck/writer > rtcheck/log 2>&1; then echo the C# builds; else grep -E 'error' rtcheck/log | sed 's/\[.*//; s#/var/tmp/able-work/agents/net/rtcheck/##' | sort -u | head -40; exit 1; fi
