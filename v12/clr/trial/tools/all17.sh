# on asusrog: builds all programs of suite.json for both targets into $N/jvm and $N/net,
# with the driver, then compares small runs. "-jvm" makes the JVM jars again.
N=/var/tmp/able-work/agents/net; source /var/tmp/able-work/env.sh
export ABLE_HOME=$N/home DOTNET_ROOT=/var/tmp/able-work/dotnet DOTNET_CLI_TELEMETRY_OPTOUT=1 XDG_CACHE_HOME=$N/cache
mkdir -p $N/net3 $N/jvm3 $N/net $N/jvm
python3 $N/suite.py "$@"
ls $N/net3 | head -4; ls $N/jvm3 | head -4
for n in $(ls $N/net3 | grep '\.dll$' | sed 's/\.dll$//'); do
  cp $N/net3/$n.dll ${OUTNET:-$N/net}/$n.dll
  if [ -f $N/jvm3/$n.jar ]; then cp $N/jvm3/$n.jar $N/jvm/$n.jar; else cp $N/jvm3/$n $N/jvm/$n.jar; fi
done
cp $N/net3/able-runtime.dll ${OUTNET:-$N/net}/ 2>/dev/null
ls $N/net | wc -l
