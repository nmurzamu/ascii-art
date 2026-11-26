package main
import ( "bufio"
	     "fmt"
	     "os"
	     "strings" ) 
func main() {
	input := os.Args[1]
	var filename string
	if len(os.Args) == 2 {
		filename = "yryszhan.txt"
	} else if len(os.Args) == 3 {
		artType := os.Args[1]
		input = os.Args[2]
		switch artType {
		case "shadow":
			filename = "shadow.txt"
		case "thinkertoy":
			filename = "thinkertoy.txt"
		default:
			fmt.Println("Unknown art type:", artType)
			return
		} }
    arts, err := Yryszhan(filename)
	if err != nil {
		fmt.Println("Ошибка при загрузке ASCII-арт:", err)
		return }
    const unifiedArtHeight = 8
	const defaultWidth = 5
    lines := strings.Split(input, `\n`)
	for _, line := range lines {
		if line == "" {
			fmt.Println()
			continue } 
		runes := []rune(line)
		for i := 0; i < unifiedArtHeight; i++ {
			for _, r := range runes {
				art, ok := arts[r]
                if !ok { art = supermen{
						 Lines: make([]string, unifiedArtHeight),
						 Width: defaultWidth, }}
				contentLine := ""
				if i < len(art.Lines) {
					contentLine = art.Lines[i]}
				paddingLength := art.Width - len(contentLine)
				if paddingLength < 0 {
					paddingLength = 0}
				paddedArt := contentLine + strings.Repeat(" ", paddingLength)
				fmt.Print(paddedArt + " ") }
			fmt.Println() }}}
type supermen struct {
	Lines []string
	Width int }
func Yryszhan(filename string) (map[rune]supermen, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err	}
	defer file.Close()
    arts := make(map[rune]supermen)
	scanner := bufio.NewScanner(file)
    var currentRune rune
	var currentArt []string
	maxWidth := 0
    for scanner.Scan() {
		line := scanner.Text()
        if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			if currentRune != 0 && len(currentArt) > 0 {
				arts[currentRune] = supermen{Lines: currentArt, Width: maxWidth}}
			currentArt = nil
			maxWidth = 0
          	r := []rune(line)
			if len(r) >= 3 {
				currentRune = r[1]
			} } else {
			currentArt = append(currentArt, line)
			if len(line) > maxWidth {
				maxWidth = len(line) } } }
	if currentRune != 0 && len(currentArt) > 0 {
		arts[currentRune] = supermen{Lines: currentArt, Width: maxWidth}
	} 
	return arts, scanner.Err()}
