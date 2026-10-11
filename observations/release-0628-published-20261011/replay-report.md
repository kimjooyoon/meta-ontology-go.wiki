Saved observation: every row below describes the recorded invocation.
Recorded file SHA-256: 118e582f96520d783021d25926365fd91dca347671c89999f49c757f0f026c9c
Reading this report made 0 model calls and 0 program executions.
Recorded claims have not been reverified. Exit 0 means this report was read, including recorded failures.

# Gooo construction result

| Observation | Result |
| --- | --- |
| Mode | <code>saved construction replay</code> |
| Entry activity | <code>Main</code> |
| Construction stage | <code>COMPLETE</code> |
| Construction decision | <code>COMPLETE&#95;FINITE</code> |
| Stop reason | <code>LOCAL&#95;AND&#95;CALLER&#95;CASES&#95;MATCHED</code> |
| Attempted programs / budget | <code>11 / 16</code> |
| Source-bounded candidate combinations | <code>16</code> |
| Rejected before caller execution | <code>0</code> |
| Selected attempt | <code>11</code> |
| Selected local checks | <code>2/2 (100.00%)</code> |
| Caller expected outputs used for selection | <code>1/1 (100.00%) matched; 0 mismatched, 0 faulted, 0 blocked, 0 unobserved; 0 additional unscored faults/blocks</code> |
| First attempt caller expected outputs | <code>0/1 (0.00%) matched; 1 mismatched, 0 faulted, 0 blocked, 0 unobserved; 0 additional unscored faults/blocks</code> |
| Initial typed path body | <code>Choose</code> |
| Initial local path search | <code>1 recorded candidates; 0 recorded local model calls</code> |
| First local candidate | <code>mask 0; EVALUATED</code> |
| First local candidate output checks | <code>1/1 (100.00%)</code> |
| First local candidate recorded condition checks | <code>not recorded</code> |
| Selected caller-program body checks | <code>mask 1; outputs 1/1 (100.00%); conditions not recorded</code> |
| Evaluation stage | <code>COMPLETE</code> |
| Evaluation expected outputs | <code>3/3 (100.00%) matched; 0 mismatched, 0 faulted, 0 blocked, 0 unobserved; 0 additional unscored faults/blocks</code> |
| Evaluation input overlap | <code>3 unique tuples&#58; 0 consumed during caller construction, 3 other; 0 duplicate rows</code> |
| Saved history replayed | <code>true</code> |
| New model calls during replay/evaluation | <code>0</code> |

Shares count the named supplied checks or expected activity outputs, not all possible inputs.
Input overlap counts caller root tuples only; local-example and model-training exposure are unknown.
Candidate uniqueness and behavior on other inputs are not assessed by this report.
Typed-path rows retain initial local search history; these candidates differ from caller program attempts.
Recorded local model calls belong to that history, including when a saved construction is replayed.
Use --format json for all attempts, values and evidence. Saved --out files remain full JSON and source.
