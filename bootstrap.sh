#!/bin/bash

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Get the current module name from go.mod
CURRENT_MODULE=$(grep -m 1 "^module " go.mod | awk '{print $2}')

if [ -z "$CURRENT_MODULE" ]; then
  echo -e "${RED}Error: Could not find module name in go.mod${NC}"
  exit 1
fi

# Check if new module name is provided
if [ -z "$1" ]; then
  echo -e "${RED}Error: New module name is required${NC}"
  echo "Usage: $0 <new-module-name>"
  echo "Example: $0 github.com/username/myproject"
  exit 1
fi

NEW_MODULE="$1"

echo -e "${GREEN}Bootstrap Script${NC}"
echo "======================================"
echo -e "Current module: ${YELLOW}$CURRENT_MODULE${NC}"
echo -e "New module:     ${YELLOW}$NEW_MODULE${NC}"
echo "======================================"
echo ""

# Confirm with user
read -p "Do you want to proceed? (y/N): " -n 1 -r
echo ""
if [[ ! $REPLY =~ ^[Yy]$ ]]; then
  echo -e "${YELLOW}Aborted.${NC}"
  exit 0
fi

echo ""
echo -e "${GREEN}[1/3] Finding and replacing module name in Go files...${NC}"

# Find all Go files and replace the module name
find . -type f -name "*.go" ! -path "*/vendor/*" ! -path "*/.git/*" -exec sed -i.bak "s|$CURRENT_MODULE|$NEW_MODULE|g" {} \;

# Remove backup files created by sed
find . -type f -name "*.go.bak" -delete

echo -e "${GREEN}✓ Replaced module name in all Go files${NC}"

echo ""
echo -e "${GREEN}[2/3] Updating go.mod module name...${NC}"

# Update the module name in go.mod
sed -i.bak "s|^module $CURRENT_MODULE|module $NEW_MODULE|" go.mod
rm -f go.mod.bak

echo -e "${GREEN}✓ Updated go.mod${NC}"

echo ""
echo -e "${GREEN}[3/3] Running go mod tidy...${NC}"

# Run go mod tidy
if go mod tidy; then
  echo -e "${GREEN}✓ go mod tidy completed successfully${NC}"
else
  echo -e "${RED}✗ go mod tidy failed${NC}"
  exit 1
fi

echo ""
echo -e "${GREEN}======================================"
echo "Bootstrap completed successfully!"
echo "======================================${NC}"
echo ""
echo "Your project has been bootstrapped with the new module name:"
echo -e "${YELLOW}$NEW_MODULE${NC}"
