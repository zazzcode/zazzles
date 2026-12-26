#!/bin/sh
# Lets real Maven print the tree of every module of every project below FOLDER/cases, offline.
#
#   run-maven.sh FOLDER REPOSITORY
#
# REPOSITORY is a local Maven repository that holds Maven's own plugins and every package that the
# projects need; the POMs of FOLDER/repo are copied into it first. Maven writes the trees of one
# project, one after the other, to FOLDER/out/<project>/tree.json and its words to .../log. A module
# without a tree is one for which Maven failed. The image is the one of the Java plan's step 0.
set -eu
folder=$(cd "$1" && pwd)
repository=$(cd "$2" && pwd)
if [ -d "$folder/repo" ]; then cp -R "$folder/repo/." "$repository/"; fi
docker run --rm --cap-drop ALL --network none -v "$folder":/work -v "$repository":/m2 maven:3.9.12-eclipse-temurin-25 sh -c '
  cd /work/cases
  for project in *; do
    rm -rf "/work/out/$project"; mkdir -p "/work/out/$project"
    (cd "$project" && mvn -o -B -ntp -fae -Dmaven.repo.local=/m2 \
      org.apache.maven.plugins:maven-dependency-plugin:3.11.0:tree \
      -DoutputType=json -DoutputFile="/work/out/$project/tree.json" -DappendOutput=true \
      > "/work/out/$project/log" 2>&1) || true
  done'
