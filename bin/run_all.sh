#!/bin/bash

INPUT=$1
if [ -z "$INPUT" ]; then
    INPUT="ten-thousand"
fi

LANGUAGES=$(ls -d */)

FILTER_DIRS="bin generate input runner"

FILTER_LANGS="carbon mojo"

for dir in $FILTER_DIRS; do
  LANGUAGES=$(echo "$LANGUAGES" | grep -v "$dir/")
done

for lang in $FILTER_LANGS; do
  LANGUAGES=$(echo "$LANGUAGES" | grep -v "$lang/")
done

for lang in $LANGUAGES; do
  echo
  lang=${lang%/}
  echo "$lang:"
  cd $lang
  make INPUT=$INPUT
  cd ..
done
