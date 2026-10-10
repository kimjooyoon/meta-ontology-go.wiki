def summarize($kind):
  group_by(.key) |
  {view:$kind,groups:length,contradictory_groups:([.[]|select((map(.label)|unique|length)>1)]|length),
   best_group_constant_correct:(map(group_by(.label)|map(length)|max)|add),
   documents:(map(length)|add)};
{
  scope:"read-only exact-array grouping of the 64 retained training documents; no model calls or training; group capacity is not learned accuracy",
  label_counts:(map(.Acceptable)|group_by(.)|map({acceptable:.[0],documents:length})),
  views:[
    (map({label:.Acceptable,key:(.CanonicalInputs|tojson)})|summarize("source only")),
    (map({label:.Acceptable,key:([.CanonicalInputs,.Outputs]|tojson)})|summarize("source and outputs")),
    (map({label:.Acceptable,key:([.CanonicalInputs,.Conditions]|tojson)})|summarize("source and conditions")),
    (map({label:.Acceptable,key:([.CanonicalInputs,.Outputs,.Conditions]|tojson)})|summarize("full canonical input"))
  ]
}
