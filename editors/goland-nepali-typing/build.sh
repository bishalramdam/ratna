#!/bin/sh
# Build the plugin against the installed GoLand. No Gradle, no downloads:
# GoLand ships a Java compiler (its JBR) and all the library jars we need.
#
#   ./build.sh           build  build/ratna-nepali-typing.jar
#   ./build.sh test      run the transliteration tests
#   ./build.sh install   build, then copy into GoLand's plugins folder (restart GoLand after)
set -e
cd "$(dirname "$0")"

IDE="${IDE:-$HOME/Applications/GoLand.app}"
[ -d "$IDE" ] || IDE=/Applications/GoLand.app
JBR="$IDE/Contents/jbr/Contents/Home/bin"
CP=$(ls "$IDE"/Contents/lib/*.jar | tr '\n' ':')
OUT=build/classes

rm -rf build && mkdir -p "$OUT"

if [ "$1" = test ]; then
  "$JBR/javac" -encoding UTF-8 --release 21 -d "$OUT" src/ratna/lekh/Lipi.java test/LipiTest.java
  exec "$JBR/java" -cp "$OUT" LipiTest
fi

"$JBR/javac" -encoding UTF-8 --release 21 -cp "$CP" -d "$OUT" src/ratna/lekh/*.java
mkdir -p "$OUT/META-INF" && cp resources/META-INF/plugin.xml "$OUT/META-INF/"
(cd "$OUT" && zip -qr ../ratna-nepali-typing.jar .)
echo "built build/ratna-nepali-typing.jar"

if [ "$1" = install ]; then
  # newest GoLand settings folder, e.g. ~/Library/Application Support/JetBrains/GoLand2026.3
  CONF=$(ls -d "$HOME/Library/Application Support/JetBrains/GoLand"* | sort | tail -1)
  # same layout as every other plugin: plugins/<name>/lib/<name>.jar
  rm -f "$CONF/plugins/ratna-nepali-typing.jar"
  mkdir -p "$CONF/plugins/ratna-nepali-typing/lib"
  cp build/ratna-nepali-typing.jar "$CONF/plugins/ratna-nepali-typing/lib/"
  echo "installed into $CONF/plugins — restart GoLand"
fi
