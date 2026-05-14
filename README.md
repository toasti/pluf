# pluf - poeladder.com uniques filter

This script fetches all collected uniques from a given poeladder.com profile and outputs a list of bases for which:

1. all T2, T3, T4, T5 uniques have been collected (T0, T1 are valuable regardless)
2. the base does not have a category other than T2, T3, T4, T5 (boss, uber, league mechanic uniques are not hidden)
3. the base is not a map

[Go](https://go.dev/) is required (maybe I'll make this into a website at some point). Run the script like below: 

```
go run main.go "https://poeladder.com/profile?isPoe2=false&ladderIdentifier=SSF_Mirage&user=toasti123-4433&refresh=1"
```

To get the poeladder.com profile link sign in on poeladder.com and in the top right click "Account" -> "View Your Profile". 

The output of the script is a semicolon separated list. In your filterblade filter, go to uniques and create a new rule. Paste the list of bases into the input field and click add; filterblade will ask whether you want to remove the bases from the other rules. Make sure that "Hide" is selected on the rule. 

![Filterblade filter creation.](/docs/filterblade.png)

If you have the "Dust/Slot Uniques" optional filter module enabled then those bases will still show up on your filter. 
