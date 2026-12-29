#!/bin/sh
# Uso: compilar.sh PASTA_DOS_SDKS SAIDA   (a pasta precisa ter os clones de NVIDIA/nvapi e ADLX)
set -e
aqui=$(dirname "$0"); s=$1; o=$2; t=$(mktemp -d)
echo '#include <windows.h>' > "$t/Windows.h"; echo '#include <wtypesbase.h>' > "$t/WTypesbase.h"
# o MinGW não tem as anotações da Microsoft; elas não mudam o código
grep -ohE '\b__(in|out|inout|success|deref|nullterminated)[a-z_]*' "$s/nvapi/nvapi.h" "$s"/nvapi/nvapi_lite_*.h | sort -u | while read -r m; do
  if grep -qE "$m\(" "$s"/nvapi/nvapi*.h; then echo "#undef $m"; echo "#define $m(...)"; else echo "#undef $m"; echo "#define $m"; fi
done > "$t/sal_vazio.h"
for f in "$s"/nvapi/*.h; do sed -E '/^#include.*nvapi_lite_sal(start|end)/d' "$f" > "$t/$(basename "$f")"; done
x86_64-w64-mingw32-gcc -shared -O1 -w -I"$t" -DSAL_VAZIO "$aqui/nvapi64.c" -o "$o/nvapi64.dll"
x86_64-w64-mingw32-gcc -shared -O1 -w -I"$t" -I"$s/ADLX" -I"$s/ADLX/SDK/Include" "$aqui/amdadlx64.c" -o "$o/amdadlx64.dll"
x86_64-w64-mingw32-gcc -shared -O1 -w "$aqui/nvml.c" -o "$o/nvml.dll"
x86_64-w64-mingw32-gcc -shared -O1 -w "$aqui/powrprof.c" -o "$o/powrprof.dll" -Wl,--export-all-symbols
