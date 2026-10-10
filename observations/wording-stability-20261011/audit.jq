def spread:
  map(select(type == "number")) | sort |
  {count:length,min:(.[0]//null),median:(if length==0 then null else .[(length/2|floor)] end),max:(.[-1]//null)};
if .schema != "gooo/wording-stability-observations/v1" or (.rows|length) != 27 or
   ([.rows[].id]|unique|length) != 27 then error("cohort identity/count changed") else . end
| {
  schema:"gooo/wording-stability-summary/v1",
  rows:(.rows|length),
  invocation_failures:([.rows[]|select(.execution.exit_code != 0)]|length),
  unreadable_outputs:([.rows[]|select(.observation == null)]|length),
  policies:[.rows|group_by(.policy)[]|
    {policy:.[0].policy, presentations:length,
     first_complete:([.[]|select(.observation.first_complete == true)]|length),
     first_incomplete:([.[]|select(.observation.first_complete == false)]|length),
     first_unobserved:([.[]|select(.observation.first_complete == null)]|length),
     total_candidate_attempts:([.[].observation.candidate_attempts]|add),
     model_calls:([.[].observation.model_calls]|add),
     native_complete_invocations:([.[]|select(.observation.runtime_total>0 and
       .observation.runtime_passed==.observation.runtime_total)]|length),
     native_cases_per_invocation:([.[].observation.runtime_total]|unique),
     whole_wall_seconds:([.[].execution.wall_ns/1000000000]|spread),
     whole_cpu_seconds:([.[]|select(.whole_command_time.user_seconds!=null and .whole_command_time.sys_seconds!=null)|
       .whole_command_time.user_seconds+.whole_command_time.sys_seconds]|spread),
     peak_rss_mib:([.[].whole_command_time.peak_rss_bytes/1048576]|spread),
     prediction_microseconds:([.[].observation.ranking.predict_ns|select(.!=null)|./1000]|spread)}],
  equivalent_forms:[.rows|map(select(.policy!="deterministic"))|
    group_by([.policy,(.id|split("-")[0])])[]|
    {policy:.[0].policy,wording:(.[0].id|split("-")[0]),presentations:length,
     feature_variants:([.[].observation.ranking.source_feature_sha256]|unique|length),
     logit_variants:([.[].observation.ranking.choice_logits]|unique|length),
     first_mask:.[0].observation.first_mask,
     first_output_passed:.[0].observation.first_output_passed,
     first_output_total:.[0].observation.first_output_total,
     first_conditions:.[0].observation.first_conditions}],
  wording_variants:[.rows|map(select(.policy!="deterministic"))|group_by(.policy)[]|
    {policy:.[0].policy,
     feature_variants:([.[].observation.ranking.source_feature_sha256]|unique|length),
     logit_variants:([.[].observation.ranking.choice_logits]|unique|length),
     first_masks:([.[].observation.first_mask]|unique)}],
  scope:"One rule family, nine equivalent presentations, three paired policies. Repeated caller cases; training exposure unknown; concurrent host regression work. No general accuracy or causal speedup claim."
}
