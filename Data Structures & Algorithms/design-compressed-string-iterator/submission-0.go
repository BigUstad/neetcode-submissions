type StringIterator struct {
    // all chars
    inputStr []rune
    // count of each char in inputStr
    inputCharCount []int
    // cursor - index of inputStr & inputCharCount
    cursor int
    // curCount of cursor(inputStr[i]). curCount <= inputCharCount[i]
    curCount int
}


func Constructor(compressedString string) StringIterator {
    numStart := false
    var curNum strings.Builder
    cursor := 0
    var inputStr []rune
    var inputCharCount []int
    for _, r := range compressedString {
        if unicode.IsNumber(r) {
            if !numStart {
                numStart = true
                curNum.Reset()
            }
            curNum.WriteRune(r)
        } else if unicode.IsLetter(r) {
            inputStr = append(inputStr, r)
            if numStart {
                curCount, _ := strconv.Atoi(curNum.String())
                inputCharCount = append(inputCharCount, curCount)
                numStart = false
            }
            cursor++
        }        
    }
    /* fmt.Println("i. ", cursor)
    fmt.Println("i. ", inputStr)
    fmt.Println("i. ", inputCharCount) */
    if len(inputCharCount) < len(inputStr) {
        // Write the last one
        curCount, _ := strconv.Atoi(curNum.String())
        inputCharCount = append(inputCharCount, curCount)
    }
    return StringIterator{
        inputStr: inputStr,
        inputCharCount: inputCharCount,
        cursor: 0,
        curCount: 0,
    }
}


func (this *StringIterator) Next() byte {
    /* fmt.Println("c = ", this.cursor)
    fmt.Println("cc = ", this.inputCharCount[this.cursor]) */
    if this.cursor >= len(this.inputStr) ||
       (this.cursor == (len(this.inputStr) - 1) && this.curCount == this.inputCharCount[this.cursor]) {
        return byte(' ')
    } 
    if this.cursor < len(this.inputStr) &&
       this.curCount == this.inputCharCount[this.cursor] {
        this.cursor++
        this.curCount = 1
    } else {
        this.curCount++
    }
    return byte(this.inputStr[this.cursor])
}


func (this *StringIterator) HasNext() bool {
    /* fmt.Println("hc = ", this.cursor, " ln = ",  len(this.inputStr))
    fmt.Println("hc cc = ", this.curCount, "ln = ", this.inputCharCount[this.cursor]) */
    beforeLast := this.cursor < len(this.inputStr) &&
            this.curCount <= this.inputCharCount[this.cursor]
    isLast := (this.cursor == (len(this.inputStr) - 1) && this.curCount == this.inputCharCount[this.cursor])
    return beforeLast && !isLast
}


/**
 * Your StringIterator object will be instantiated and called as such:
 * obj := Constructor(compressedString);
 * param_1 := obj.Next();
 * param_2 := obj.HasNext();
 */
