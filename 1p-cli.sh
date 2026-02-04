#!/bin/bash

DATA_FILE="episodes.json"

if [ ! -f "$DATA_FILE" ]; then
    echo "Error: $DATA_FILE not found. Run extract.sh first."
    exit 1
fi

# --- CONFIGURATION ---
# ANSI Colors
HL_COLOR='\033[7m'  # Reverse video for selection
RESET='\033[0m'
BLUE='\033[1;34m'
GREEN='\033[1;32m'
YELLOW='\033[1;33m'

# Hide cursor
echo -ne "\033[?25l"

# Restore cursor on exit
trap 'echo -ne "\033[?25h"; clear; exit' INT TERM EXIT

# --- DATA FUNCTIONS ---

get_episode_list() {
    # Returns sorted list of episode numbers
    grep -o '"[0-9]\+": {' "$DATA_FILE" | tr -d '": {' | sort -n
}

get_links_block() {
    local ep="$1"
    # Extract just the block for the episode
    sed -n "/\"$ep\": {/,/},/p" "$DATA_FILE" | grep "\": \""
}

# --- TUI ENGINE ---

# Function to draw a menu and return the selected index
# Usage: draw_menu "Title" "Option1" "Option2" ...
draw_menu() {
    local title="$1"
    shift
    local original_options=("$@")
    
    # These arrays handle the mapping between what is shown and the actual data
    local visible_indices=()
    for ((i=0; i<${#original_options[@]}; i++)); do
        visible_indices+=($i)
    done

    local selected=0
    local start_idx=0
    local max_visible=10
    local search_query=""
    
    while true; do
        local num_visible=${#visible_indices[@]}
        
        clear
        echo -e "${BLUE}========================================${RESET}"
        echo -e "${BLUE}   $title ${RESET}"
        echo -e "${BLUE}========================================${RESET}"
        
        if [ ! -z "$search_query" ]; then
            echo -e "Filter: ${YELLOW}$search_query${RESET}"
        else
            echo -e "Use ${GREEN}UP/DOWN${RESET} to move, ${GREEN}/${RESET} to search"
        fi
        echo "----------------------------------------"

        if [ $num_visible -eq 0 ]; then
            echo "   (No matches found)"
        fi

        # Calculate scrolling window
        local end_idx=$((start_idx + max_visible))
        
        for ((i=start_idx; i<end_idx && i<num_visible; i++)); do
            # Get the actual index in the original array
            local original_idx=${visible_indices[$i]}
            local label="${original_options[$original_idx]}"
            
            if [ "$i" -eq "$selected" ]; then
                echo -e "${HL_COLOR} > $label ${RESET}"
            else
                echo -e "   $label"
            fi
        done
        
        # Scroll indicators
        if [ $num_visible -gt $max_visible ]; then
            echo "----------------------------------------"
            echo "($((selected+1))/$num_visible)"
        fi

        # Input handling
        read -rsn1 key
        
        # Handle Escape Sequences for Arrow Keys
        if [[ "$key" == $'\x1b' ]]; then
            read -rsn2 -t 0.1 key2
            if [[ "$key2" == "[A" ]]; then key="w"; fi # Up Arrow
            if [[ "$key2" == "[B" ]]; then key="s"; fi # Down Arrow
        fi

        case "$key" in
            w|W) # Up
                if [ $selected -gt 0 ]; then
                    ((selected--))
                    if [ $selected -lt $start_idx ]; then ((start_idx--)); fi
                fi
                ;;
            s|S) # Down
                if [ $selected -lt $((num_visible-1)) ]; then
                    ((selected++))
                    if [ $selected -ge $((start_idx + max_visible)) ]; then ((start_idx++)); fi
                fi
                ;;
            /) # Search Mode
                echo -ne "\n${YELLOW}Search query: ${RESET}"
                # Show cursor temporarily
                echo -ne "\033[?25h"
                read -e query
                echo -ne "\033[?25l"
                
                search_query=$query
                visible_indices=()
                
                # Rebuild visible index list based on query (Case insensitive)
                for ((i=0; i<${#original_options[@]}; i++)); do
                    if echo "${original_options[$i]}" | grep -iq "$search_query"; then
                        visible_indices+=($i)
                    fi
                done
                
                # Reset Selection
                selected=0
                start_idx=0
                ;;
            "") # Enter key
                if [ $num_visible -gt 0 ]; then
                    # Return the ORIGINAL index, not the visible one
                    return ${visible_indices[$selected]}
                fi
                ;;
            q|Q)
                return 255
                ;;
        esac
    done
}

# --- MAIN LOOP ---

while true; do
    # 1. Load Episodes
    mapfile -t EPISODES < <(get_episode_list)
    
    if [ ${#EPISODES[@]} -eq 0 ]; then
        echo "No episodes found in json."
        exit 1
    fi
    
    # Format for display
    DISPLAY_EPS=()
    for ep in "${EPISODES[@]}"; do
        DISPLAY_EPS+=("Episode $ep")
    done

    # 2. Episode Menu
    draw_menu "1P-NATIVE: EPISODE LIST" "${DISPLAY_EPS[@]}"
    choice_idx=$?

    if [ $choice_idx -eq 255 ]; then
        clear
        echo "Bye!"
        exit 0
    fi

    SELECTED_EP="${EPISODES[$choice_idx]}"

    while true; do
        # 3. Load Links for Episode
        BLOCK=$(get_links_block "$SELECTED_EP")
        
        # Parse into arrays
        LINK_LABELS=()
        LINK_URLS=()
        
        while IFS= read -r line; do
             # Clean Label
             lbl=$(echo "$line" | awk -F'": "' '{gsub(/^[ \t]+"/, "", $1); print $1}')
             # Clean URL
             url=$(echo "$line" | awk -F'": "' '{print $2}' | sed 's/",//g; s/"$//g')
             
             if [ ! -z "$lbl" ]; then
                LINK_LABELS+=("$lbl")
                LINK_URLS+=("$url")
             fi
        done <<< "$BLOCK"

        if [ ${#LINK_LABELS[@]} -eq 0 ]; then
             echo "No links found."
             sleep 1
             break
        fi

        # 4. Link Menu
        draw_menu "EPISODE $SELECTED_EP LINKS" "${LINK_LABELS[@]}"
        link_idx=$?

        if [ $link_idx -eq 255 ]; then
            break # Back to episode list
        fi

        SELECTED_URL="${LINK_URLS[$link_idx]}"

        # 5. Action Menu
        draw_menu "ACTION: ${LINK_LABELS[$link_idx]}" "Play in VLC" "Show URL"
        action_idx=$?
        
        if [ $action_idx -eq 255 ]; then
            continue
        fi

        if [ $action_idx -eq 0 ]; then
            clear
            echo -e "${GREEN}Launching VLC...${RESET}"
            nohup vlc "$SELECTED_URL" >/dev/null 2>&1 & 
            sleep 1
        elif [ $action_idx -eq 1 ]; then
            clear
            echo -e "${BLUE}URL:${RESET}"
            echo "$SELECTED_URL"
            echo ""
            read -p "Press Enter to continue..."
        fi
    done
done