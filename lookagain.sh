#!/bin/bash

# Find all .sh files in current directory and subdirectories
# Print only the filename without extension and sort in descending order

find . -type f -name "*.sh" -exec basename {} .sh \; | sort -r
