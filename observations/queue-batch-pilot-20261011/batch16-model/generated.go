package main

//gooo:generated:start id="queuebatch://activity/main" kind="activity"
func GoooComposedActivity0(input int64) int64 {
	var pending = GoooComposedActivity0Call0(input)
	return GoooComposedActivity0Call1(pending)
}
func GoooComposedActivity0Call0(input int64) int64 {
	if input < 0 {
		return 0
	} else {
		return input
	}
}
func GoooComposedActivity0Call1(input int64) int64 {
	if input < 16 {
		return input
	} else {
		return 16
	}
}

//gooo:generated:end id="queuebatch://activity/main" kind="activity"
