#!/bin/bash

# ELK Data Cleanup Script
# Usage: ./elk-cleanup.sh [option]

ELASTICSEARCH_URL="localhost:9200"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}🔧 ELK Data Cleanup Tool${NC}"
echo "================================"

# Function to show indices
show_indices() {
    echo -e "\n${YELLOW}📊 Current Elasticsearch Indices:${NC}"
    curl -s -X GET "${ELASTICSEARCH_URL}/_cat/indices?v" | head -1
    curl -s -X GET "${ELASTICSEARCH_URL}/_cat/indices?v" | tail -n +2 | sort
}

# Function to delete all indices
delete_all_indices() {
    echo -e "\n${RED}⚠️  WARNING: This will delete ALL indices!${NC}"
    read -p "Are you sure? Type 'yes' to continue: " confirm
    if [[ $confirm == "yes" ]]; then
        echo -e "\n${RED}🗑️  Deleting all indices...${NC}"
        curl -s -X DELETE "${ELASTICSEARCH_URL}/_all" > /dev/null
        if [[ $? -eq 0 ]]; then
            echo -e "${GREEN}✅ All indices deleted successfully${NC}"
        else
            echo -e "${RED}❌ Failed to delete indices${NC}"
        fi
    else
        echo -e "${YELLOW}❌ Operation cancelled${NC}"
    fi
}

# Function to delete indices by pattern
delete_by_pattern() {
    local pattern=$1
    if [[ -z $pattern ]]; then
        read -p "Enter index pattern (e.g., 'golang-logs-*'): " pattern
    fi
    
    echo -e "\n${YELLOW}🔍 Finding indices matching pattern: ${pattern}${NC}"
    indices=$(curl -s -X GET "${ELASTICSEARCH_URL}/_cat/indices/${pattern}?h=index" 2>/dev/null)
    
    if [[ -z $indices ]]; then
        echo -e "${YELLOW}📝 No indices found matching pattern: ${pattern}${NC}"
        return
    fi
    
    echo -e "${YELLOW}📋 Found indices:${NC}"
    echo "$indices"
    
    read -p "Delete these indices? (y/n): " confirm
    if [[ $confirm == "y" || $confirm == "Y" ]]; then
        echo -e "\n${RED}🗑️  Deleting indices...${NC}"
        curl -s -X DELETE "${ELASTICSEARCH_URL}/${pattern}" > /dev/null
        if [[ $? -eq 0 ]]; then
            echo -e "${GREEN}✅ Indices deleted successfully${NC}"
        else
            echo -e "${RED}❌ Failed to delete indices${NC}"
        fi
    else
        echo -e "${YELLOW}❌ Operation cancelled${NC}"
    fi
}

# Function to delete documents by query
delete_by_query() {
    local index=$1
    local query=$2
    
    if [[ -z $index ]]; then
        read -p "Enter index name (or * for all): " index
    fi
    
    if [[ -z $query ]]; then
        echo -e "\n${YELLOW}📝 Example queries:${NC}"
        echo "  - service_name:tracer"
        echo "  - operation:STORE"
        echo "  - grpc_user-id:user123"
        echo "  - level:error"
        read -p "Enter query: " query
    fi
    
    echo -e "\n${YELLOW}🔍 Deleting documents from ${index} where ${query}${NC}"
    
    # Show count first
    count=$(curl -s -X GET "${ELASTICSEARCH_URL}/${index}/_count?q=${query}" | jq -r '.count' 2>/dev/null)
    if [[ $count =~ ^[0-9]+$ ]]; then
        echo -e "${BLUE}📊 Found ${count} documents matching query${NC}"
        if [[ $count -eq 0 ]]; then
            echo -e "${YELLOW}📝 No documents to delete${NC}"
            return
        fi
    fi
    
    read -p "Proceed with deletion? (y/n): " confirm
    if [[ $confirm == "y" || $confirm == "Y" ]]; then
        result=$(curl -s -X POST "${ELASTICSEARCH_URL}/${index}/_delete_by_query" \
            -H "Content-Type: application/json" \
            -d "{\"query\": {\"query_string\": {\"query\": \"${query}\"}}}")
        
        deleted=$(echo $result | jq -r '.deleted' 2>/dev/null)
        if [[ $deleted =~ ^[0-9]+$ ]]; then
            echo -e "${GREEN}✅ Deleted ${deleted} documents${NC}"
        else
            echo -e "${RED}❌ Failed to delete documents${NC}"
            echo "Response: $result"
        fi
    else
        echo -e "${YELLOW}❌ Operation cancelled${NC}"
    fi
}

# Function to delete old indices (by date)
delete_old_indices() {
    local days=$1
    if [[ -z $days ]]; then
        read -p "Delete indices older than how many days? " days
    fi
    
    if ! [[ $days =~ ^[0-9]+$ ]]; then
        echo -e "${RED}❌ Invalid number of days${NC}"
        return
    fi
    
    echo -e "\n${YELLOW}🔍 Finding indices older than ${days} days...${NC}"
    
    # Calculate cutoff date
    if [[ "$OSTYPE" == "darwin"* ]]; then
        # macOS
        cutoff_date=$(date -v-${days}d +%Y.%m.%d)
    else
        # Linux
        cutoff_date=$(date -d "${days} days ago" +%Y.%m.%d)
    fi
    
    echo -e "${BLUE}📅 Cutoff date: ${cutoff_date}${NC}"
    
    # Find old indices (assuming date format in index name)
    old_indices=$(curl -s -X GET "${ELASTICSEARCH_URL}/_cat/indices?h=index" | \
        grep -E '[0-9]{4}\.[0-9]{2}\.[0-9]{2}' | \
        while read index; do
            index_date=$(echo $index | grep -oE '[0-9]{4}\.[0-9]{2}\.[0-9]{2}')
            if [[ $index_date < $cutoff_date ]]; then
                echo $index
            fi
        done)
    
    if [[ -z $old_indices ]]; then
        echo -e "${YELLOW}📝 No old indices found${NC}"
        return
    fi
    
    echo -e "${YELLOW}📋 Old indices to delete:${NC}"
    echo "$old_indices"
    
    read -p "Delete these indices? (y/n): " confirm
    if [[ $confirm == "y" || $confirm == "Y" ]]; then
        echo "$old_indices" | while read index; do
            if [[ -n $index ]]; then
                echo -e "${RED}🗑️  Deleting ${index}...${NC}"
                curl -s -X DELETE "${ELASTICSEARCH_URL}/${index}" > /dev/null
            fi
        done
        echo -e "${GREEN}✅ Old indices deleted${NC}"
    else
        echo -e "${YELLOW}❌ Operation cancelled${NC}"
    fi
}

# Function to show storage usage
show_storage() {
    echo -e "\n${BLUE}💾 Storage Usage:${NC}"
    curl -s -X GET "${ELASTICSEARCH_URL}/_cat/indices?v&h=index,docs.count,store.size&s=store.size:desc"
    
    echo -e "\n${BLUE}📊 Cluster Stats:${NC}"
    curl -s -X GET "${ELASTICSEARCH_URL}/_cluster/stats?pretty" | jq '.indices.store, .indices.docs'
}

# Main menu
show_menu() {
    echo -e "\n${BLUE}🔧 Choose an option:${NC}"
    echo "1. Show current indices"
    echo "2. Delete all indices (⚠️  DANGEROUS)"
    echo "3. Delete indices by pattern"
    echo "4. Delete documents by query"
    echo "5. Delete old indices by date"
    echo "6. Show storage usage"
    echo "7. Exit"
    echo ""
}

# Handle command line arguments
case $1 in
    "show"|"list"|"1")
        show_indices
        ;;
    "delete-all"|"2")
        delete_all_indices
        ;;
    "delete-pattern"|"3")
        delete_by_pattern $2
        ;;
    "delete-query"|"4")
        delete_by_query $2 $3
        ;;
    "delete-old"|"5")
        delete_old_indices $2
        ;;
    "storage"|"6")
        show_storage
        ;;
    "help"|"-h"|"--help")
        echo "Usage: $0 [option] [parameters]"
        echo ""
        echo "Options:"
        echo "  show                    - Show current indices"
        echo "  delete-all              - Delete all indices"
        echo "  delete-pattern [pattern] - Delete indices by pattern"
        echo "  delete-query [index] [query] - Delete documents by query"
        echo "  delete-old [days]       - Delete indices older than N days"
        echo "  storage                 - Show storage usage"
        echo ""
        echo "Examples:"
        echo "  $0 show"
        echo "  $0 delete-pattern 'golang-logs-*'"
        echo "  $0 delete-query '*' 'service_name:tracer'"
        echo "  $0 delete-old 7"
        ;;
    *)
        # Interactive mode
        while true; do
            show_menu
            read -p "Enter your choice (1-7): " choice
            case $choice in
                1) show_indices ;;
                2) delete_all_indices ;;
                3) delete_by_pattern ;;
                4) delete_by_query ;;
                5) delete_old_indices ;;
                6) show_storage ;;
                7) echo -e "${GREEN}👋 Goodbye!${NC}"; exit 0 ;;
                *) echo -e "${RED}❌ Invalid option${NC}" ;;
            esac
            echo -e "\n${YELLOW}Press Enter to continue...${NC}"
            read
        done
        ;;
esac 