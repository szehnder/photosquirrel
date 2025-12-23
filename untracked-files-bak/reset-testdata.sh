#!/bin/bash

# Reset testdata/free_images directory to original state
# This script moves all files from PhotoSquirrel-Duplicates folders back to their parent directory

set -e  # Exit on any error

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TESTDATA_DIR="$SCRIPT_DIR/testdata/free_images"

echo "🔍 Scanning for PhotoSquirrel-Duplicates folders in $TESTDATA_DIR..."

# Check if the testdata directory exists
if [ ! -d "$TESTDATA_DIR" ]; then
    echo "❌ Error: testdata/free_images directory not found at $TESTDATA_DIR"
    exit 1
fi

# Find all PhotoSquirrel-Duplicates directories
DUPLICATE_DIRS=$(find "$TESTDATA_DIR" -type d -name "PhotoSquirrel-Duplicates" 2>/dev/null)

if [ -z "$DUPLICATE_DIRS" ]; then
    echo "✅ No PhotoSquirrel-Duplicates folders found. Directory is already in original state."
    exit 0
fi

echo "📁 Found PhotoSquirrel-Duplicates folders:"
echo "$DUPLICATE_DIRS" | sed 's/^/  - /'

# Process each PhotoSquirrel-Duplicates directory
moved_count=0
for dup_dir in $DUPLICATE_DIRS; do
    echo ""
    echo "🔄 Processing: $dup_dir"
    
    # Get the parent directory (where files should be moved back to)
    parent_dir=$(dirname "$dup_dir")
    echo "   Moving files back to: $parent_dir"
    
    # Check if the duplicates directory has any files
    if [ -z "$(ls -A "$dup_dir" 2>/dev/null)" ]; then
        echo "   ⚠️  Directory is empty, skipping..."
        continue
    fi
    
    # Move all files from the duplicates directory back to the parent
    for file in "$dup_dir"/*; do
        if [ -f "$file" ]; then
            filename=$(basename "$file")
            target_path="$parent_dir/$filename"
            
            # Check if a file with the same name already exists in the parent
            if [ -f "$target_path" ]; then
                echo "   ⚠️  File $filename already exists in parent directory, skipping..."
                continue
            fi
            
            echo "   📄 Moving: $filename"
            mv "$file" "$target_path"
            ((moved_count++))
        fi
    done
    
    # Remove the empty PhotoSquirrel-Duplicates directory
    if [ -z "$(ls -A "$dup_dir" 2>/dev/null)" ]; then
        echo "   🗑️  Removing empty directory: $dup_dir"
        rmdir "$dup_dir"
    else
        echo "   ⚠️  Directory not empty, leaving: $dup_dir"
    fi
done

echo ""
echo "✅ Reset complete!"
echo "📊 Summary:"
echo "   - Moved $moved_count files back to original locations"
echo "   - Removed empty PhotoSquirrel-Duplicates directories"
echo ""
echo "🎯 The testdata/free_images directory is now back to its original state." 