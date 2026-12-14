
import (
    "github.com/emirpasic/gods/sets/hashset"
    "github.com/emirpasic/gods/sets/linkedhashset"
)
type FirstUnique struct {
    numSet *hashset.Set
    lhSet *linkedhashset.Set
}
func Constructor(nums []int) FirstUnique {
    var fu FirstUnique
    fu.numSet = hashset.New()
    fu.lhSet = linkedhashset.New()
    for _, value := range nums {
        fu.Add(value)
    }
    return fu
}


func (this *FirstUnique) ShowFirstUnique() int {
    it := this.lhSet.Iterator()
    if it.First() {
        return it.Value().(int)
    }
    return -1
}


func (this *FirstUnique) Add(value int)  {
    if !this.numSet.Contains(value) {
        this.lhSet.Add(value)
    } else {
        this.lhSet.Remove(value)
    }
    this.numSet.Add(value)
}

/**
 * Your FirstUnique object will be instantiated and called as such:
 * obj := Constructor(nums);
 * param_1 := obj.ShowFirstUnique();
 * obj.Add(value);
 */
