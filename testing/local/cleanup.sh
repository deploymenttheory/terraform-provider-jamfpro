#!/bin/bash
RUNID=""
FORCE=false

while getopts "r:f" opt; do
  case $opt in
    r)
      RUNID=$OPTARG
      ;;
    f)
      FORCE=true
      ;;
    \?)
      echo "Invalid option: -$OPTARG" >&2
      exit 1
      ;;
  esac
done

# Run from testing/, whatever folder this was called from.
cd "$(dirname "$0")/.." || exit 1

printf "\n##### BEGINNING CLEANUP #####\n"
printf "Purging data source files in /data_sources...\n"
rm -rf ./data_sources
printf "purging resources in jamfpro...\n"

if [ "$FORCE" = true ]; then
  python3 action_scripts/cleanup.py -f
elif [ -n "$RUNID" ]; then
  python3 action_scripts/cleanup.py -r "$RUNID"
else
  python3 action_scripts/cleanup.py
fi
