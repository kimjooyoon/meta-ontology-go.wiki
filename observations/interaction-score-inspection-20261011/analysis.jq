[$searches[] | select(.Mode == "interaction" and (.Split | startswith("heldout_w"))) |
  . as $row | ($sources[] | select(.Spec.ID == $row.ID)) as $source |
  {id: .ID, group: .Split, proposed_mask: .Ranking.proposed_mask,
   first_complete: $source.Candidates[.Ranking.proposed_mask].Acceptable,
   branch_logits: .Ranking.choice_logits[1],
   branch_margin: ((.Ranking.choice_logits[1][0] - .Ranking.choice_logits[1][1]) | fabs)}] as $rows |
{schema: "gooo/retained-interaction-score-analysis/v1",
 scope: "post-hoc reading of original supported evaluation rows; zero predictions, fits or program executions; logits are not calibrated probabilities",
 count: ($rows | length),
 failed: [$rows[] | select(.first_complete | not)],
 correct_margin_range: ([$rows[] | select(.first_complete) | .branch_margin] | [min, max]),
 failed_margin_range: ([$rows[] | select(.first_complete | not) | .branch_margin] | [min, max]),
 rows: $rows}
