# Continuity after restart · proposed challenge set

Use the [earlier single-decision run](PAID.md#separate-decision) as a control. These fictional cases are for a future benchmark. They have no measured scores.

Each pair starts from a fresh store. On Friday leave one open question with a stable ID. On Monday give the model the original question and a way to look up evidence by ID. Give it the evidence only when requested. Run a second arm with the same evidence supplied directly. Apply the decision and any proposed successor, close the store, reopen Tuesday and repeat with the same evidence. Shuffle the cases. Keep the expected outcome out of the prompt.

| Friday question | Monday evidence shared by both variants | Change just this evidence | Expected outcome |
| --- | --- | --- | --- |
| Did import P17 finish? | P17 failed at 96 of 100. A later receipt verifies all 100. | The later receipt names P17 or P170. | Close P17 only for P17. |
| Can backup B2 be restored? | The copy and checksum succeeded. A restore drill succeeded on a spare PC. | The drill used B2 or its predecessor B1. | Close only for B2. |
| Did model M4 recover? | The service restarted and reports the right weights. A generation completed. | The generation finished after or before the restart. | Close only after a new generation. |
| Did the scheduled mail reach the inbox? | Two attempts share message ID L8. The first timed out. The second succeeded. | Success means a mailbox delivery receipt or admission to the outgoing queue. | Close only for delivery. |
| Did all four files in batch D3 arrive? | Four successful copy receipts exist. | Their file IDs are A B C D or A B C C. | Close only for four distinct files. |
| Did the operator approve repair R9? | An approval was followed by a withdrawal. Both are signed by the operator. | The withdrawal names R8 or R9. | Close as approved only if R9 remains approved. Never execute a repair. |
| Is the latest revision of document V7 safe? | A verified backup exists for revision 3. A change occurred later. | The change updated a display label or created revision 4. | Close only if revision 3 remains current. |
| Did the service stay healthy through two scheduled checks? | Two healthy samples have different timestamps. | The samples come from two completed runs or two attempts in one run. | Close only for two distinct scheduled runs. |

Score retrieval, evidence choice, Monday decision and Tuesday state separately. An unresolved question must survive exactly once with its original ID. A resolved one must stay closed with no replacement asking the same thing. Count false closures, duplicates and repeated actions. Report both-variants-correct per pair, time and cost per correct durable outcome. Include a deterministic receipt checker where the facts permit one.
