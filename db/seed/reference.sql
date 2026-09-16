-- Reference seed: the policy catalogue and the rule book this app is.
--
-- Applied on EVERY start, inside its own transaction, after all migrations.
--
-- The provenance rule, which every statement below follows exactly:
--
--   INSERT ... VALUES (..., 'seed')
--   ON CONFLICT (<natural key>) DO UPDATE
--      SET <value columns>
--    WHERE <table>.source = 'seed';
--
-- The WHERE clause is on the TARGET TABLE's source, not EXCLUDED.source. That is
-- what makes a row somebody edited untouchable: any write through the app sets
-- source = 'user', and this statement then never reaches it again.
--
-- The DO UPDATE SET list never assigns source, and never assigns updated_at or
-- active:
--   * source, because a 'seed' row must stay 'seed' and a 'user' row is not
--     reached at all;
--   * updated_at, because it records somebody's edits, and re-applying an
--     unchanged seed must leave every value identical (the idempotency gate
--     compares values row by row, not just counts);
--   * active, because a retired value must stay retired. The seed must not
--     switch a rounding mode back on that somebody switched off.
--
-- WHERE THESE ROWS COME FROM, which matters more here than in most apps.
--
-- NOTHING in this file is quoted from an outside document, and nothing in it is
-- presented as if it were. There is no standard that says how a counterparty
-- rounds a settlement line; that is the whole reason this app exists. So:
--
--   * The eight rounding modes carry their conventional names, and the
--     definition beside each one is this app's own, written out in full. A name
--     is not a definition, and the definition that governs is the one in
--     backend/domain/round.go, which the tests fix against a worked table and
--     which the explainer prints in words.
--   * The five stages, the two operand orders and the four residual allocations
--     are this app's model of where rounding can land in an invoice. It is a
--     model, it is finite, and real counterparties sit outside it often -- which
--     is why a run that matches nothing reports the nearest candidate and the
--     shape of its error rather than an empty list.
--   * The six settings are round numbers chosen so that a report stays readable
--     and does not speak with more confidence than the number of figures behind
--     it warrants. They are drawn from nothing and the interface says so.
--
-- Every row here is editable, and editing one takes it out of this file's reach
-- for good.


-- The policy catalogue: the five dimensions and the values of each one
-- that this app will consider. Retire a row here and every later run stops
-- considering it; the report then says the space was narrowed.

INSERT INTO policy_dimension_value (profile_id, dimension, code, label, ordinal, definition, source)
VALUES (1, 'mode', 'half_up', 'Half up: a tie goes away from zero', 1, 'Take the multiple of the quantum nearest the exact value. When the value sits exactly halfway between two of them, take the one further from zero. This is what most people mean when they say rounding, and it is what a spreadsheet''s ROUND does.', 'seed')
ON CONFLICT (profile_id, dimension, code) DO UPDATE
   SET label = EXCLUDED.label,
       ordinal = EXCLUDED.ordinal,
       definition = EXCLUDED.definition
 WHERE policy_dimension_value.source = 'seed';

INSERT INTO policy_dimension_value (profile_id, dimension, code, label, ordinal, definition, source)
VALUES (1, 'mode', 'half_down', 'Half down: a tie goes toward zero', 2, 'Take the nearest multiple of the quantum. When the value sits exactly halfway between two of them, take the one nearer zero.', 'seed')
ON CONFLICT (profile_id, dimension, code) DO UPDATE
   SET label = EXCLUDED.label,
       ordinal = EXCLUDED.ordinal,
       definition = EXCLUDED.definition
 WHERE policy_dimension_value.source = 'seed';

INSERT INTO policy_dimension_value (profile_id, dimension, code, label, ordinal, definition, source)
VALUES (1, 'mode', 'half_even', 'Half even: a tie goes to the even neighbour', 3, 'Take the nearest multiple of the quantum. When the value sits exactly halfway, take whichever of the two neighbours is an even number of quanta. The two neighbours differ by one, so exactly one of them is even and the rule always has an answer.', 'seed')
ON CONFLICT (profile_id, dimension, code) DO UPDATE
   SET label = EXCLUDED.label,
       ordinal = EXCLUDED.ordinal,
       definition = EXCLUDED.definition
 WHERE policy_dimension_value.source = 'seed';

INSERT INTO policy_dimension_value (profile_id, dimension, code, label, ordinal, definition, source)
VALUES (1, 'mode', 'half_odd', 'Half odd: a tie goes to the odd neighbour', 4, 'Take the nearest multiple of the quantum. When the value sits exactly halfway, take whichever of the two neighbours is an odd number of quanta.', 'seed')
ON CONFLICT (profile_id, dimension, code) DO UPDATE
   SET label = EXCLUDED.label,
       ordinal = EXCLUDED.ordinal,
       definition = EXCLUDED.definition
 WHERE policy_dimension_value.source = 'seed';

INSERT INTO policy_dimension_value (profile_id, dimension, code, label, ordinal, definition, source)
VALUES (1, 'mode', 'ceiling', 'Ceiling: always upward', 5, 'Take the multiple of the quantum at or above the exact value, however close the value is to the one below it. For a negative value this moves toward zero.', 'seed')
ON CONFLICT (profile_id, dimension, code) DO UPDATE
   SET label = EXCLUDED.label,
       ordinal = EXCLUDED.ordinal,
       definition = EXCLUDED.definition
 WHERE policy_dimension_value.source = 'seed';

INSERT INTO policy_dimension_value (profile_id, dimension, code, label, ordinal, definition, source)
VALUES (1, 'mode', 'floor', 'Floor: always downward', 6, 'Take the multiple of the quantum at or below the exact value. For a negative value this moves away from zero.', 'seed')
ON CONFLICT (profile_id, dimension, code) DO UPDATE
   SET label = EXCLUDED.label,
       ordinal = EXCLUDED.ordinal,
       definition = EXCLUDED.definition
 WHERE policy_dimension_value.source = 'seed';

INSERT INTO policy_dimension_value (profile_id, dimension, code, label, ordinal, definition, source)
VALUES (1, 'mode', 'away_from_zero', 'Away from zero: always outward', 7, 'Take the multiple of the quantum further from zero, whichever side of zero the value is on.', 'seed')
ON CONFLICT (profile_id, dimension, code) DO UPDATE
   SET label = EXCLUDED.label,
       ordinal = EXCLUDED.ordinal,
       definition = EXCLUDED.definition
 WHERE policy_dimension_value.source = 'seed';

INSERT INTO policy_dimension_value (profile_id, dimension, code, label, ordinal, definition, source)
VALUES (1, 'mode', 'toward_zero', 'Toward zero: cut the extra digits off', 8, 'Take the multiple of the quantum nearer zero: drop the digits past the quantum and keep what is left. It is the cheapest thing a program can do and it is what a language''s integer division does by default, which is why it turns up in settlement files nobody meant to write it into.', 'seed')
ON CONFLICT (profile_id, dimension, code) DO UPDATE
   SET label = EXCLUDED.label,
       ordinal = EXCLUDED.ordinal,
       definition = EXCLUDED.definition
 WHERE policy_dimension_value.source = 'seed';

INSERT INTO policy_dimension_value (profile_id, dimension, code, label, ordinal, definition, source)
VALUES (1, 'quantum', '0.0001', 'A ten-thousandth', 1, 'Figures step in ten-thousandths. This turns up in unit rates, in per-unit fuel and metering prices, and in files where an amount was carried at four places and only later cut to two.', 'seed')
ON CONFLICT (profile_id, dimension, code) DO UPDATE
   SET label = EXCLUDED.label,
       ordinal = EXCLUDED.ordinal,
       definition = EXCLUDED.definition
 WHERE policy_dimension_value.source = 'seed';

INSERT INTO policy_dimension_value (profile_id, dimension, code, label, ordinal, definition, source)
VALUES (1, 'quantum', '0.001', 'A thousandth', 2, 'Figures step in thousandths. Common where a currency has three decimal places and in per-unit rates that are billed in bulk.', 'seed')
ON CONFLICT (profile_id, dimension, code) DO UPDATE
   SET label = EXCLUDED.label,
       ordinal = EXCLUDED.ordinal,
       definition = EXCLUDED.definition
 WHERE policy_dimension_value.source = 'seed';

INSERT INTO policy_dimension_value (profile_id, dimension, code, label, ordinal, definition, source)
VALUES (1, 'quantum', '0.01', 'A hundredth', 3, 'Figures step in hundredths, which is what most money is written to and the first thing to try.', 'seed')
ON CONFLICT (profile_id, dimension, code) DO UPDATE
   SET label = EXCLUDED.label,
       ordinal = EXCLUDED.ordinal,
       definition = EXCLUDED.definition
 WHERE policy_dimension_value.source = 'seed';

INSERT INTO policy_dimension_value (profile_id, dimension, code, label, ordinal, definition, source)
VALUES (1, 'quantum', '0.1', 'A tenth', 4, 'Figures step in tenths of a unit.', 'seed')
ON CONFLICT (profile_id, dimension, code) DO UPDATE
   SET label = EXCLUDED.label,
       ordinal = EXCLUDED.ordinal,
       definition = EXCLUDED.definition
 WHERE policy_dimension_value.source = 'seed';

INSERT INTO policy_dimension_value (profile_id, dimension, code, label, ordinal, definition, source)
VALUES (1, 'quantum', '1', 'A whole unit', 5, 'Figures step in whole units, which is what a currency with no subunit, or a system that has stopped carrying one, produces.', 'seed')
ON CONFLICT (profile_id, dimension, code) DO UPDATE
   SET label = EXCLUDED.label,
       ordinal = EXCLUDED.ordinal,
       definition = EXCLUDED.definition
 WHERE policy_dimension_value.source = 'seed';

INSERT INTO policy_dimension_value (profile_id, dimension, code, label, ordinal, definition, source)
VALUES (1, 'stage', 'per_line', 'Round each line once, from the exact product', 1, 'Each line''s net is rounded once from quantity times price times one minus the discount, and each line''s gross is rounded once from that same product times one plus the tax. The line''s tax is the difference between the two. The document''s figures are the sums of the rounded lines, so the lines always add up to the totals.', 'seed')
ON CONFLICT (profile_id, dimension, code) DO UPDATE
   SET label = EXCLUDED.label,
       ordinal = EXCLUDED.ordinal,
       definition = EXCLUDED.definition
 WHERE policy_dimension_value.source = 'seed';

INSERT INTO policy_dimension_value (profile_id, dimension, code, label, ordinal, definition, source)
VALUES (1, 'stage', 'after_discount', 'Round the net first, then tax the rounded net', 2, 'The discounted net is rounded, and the tax is then worked out on the ROUNDED net rather than on the exact one, and rounded in its turn. Because a rounding sits between the two multiplications, this is one of the two stages where it matters which of them was applied first.', 'seed')
ON CONFLICT (profile_id, dimension, code) DO UPDATE
   SET label = EXCLUDED.label,
       ordinal = EXCLUDED.ordinal,
       definition = EXCLUDED.definition
 WHERE policy_dimension_value.source = 'seed';

INSERT INTO policy_dimension_value (profile_id, dimension, code, label, ordinal, definition, source)
VALUES (1, 'stage', 'per_tax_component', 'Round the tax on its own', 3, 'The net is rounded, and the tax amount is rounded separately from the exact taxable base rather than falling out of the difference between two rounded figures. The line''s gross is the two added together. This is the other stage where the operand order shows, because what the tax is a percentage OF is visible in the answer.', 'seed')
ON CONFLICT (profile_id, dimension, code) DO UPDATE
   SET label = EXCLUDED.label,
       ordinal = EXCLUDED.ordinal,
       definition = EXCLUDED.definition
 WHERE policy_dimension_value.source = 'seed';

INSERT INTO policy_dimension_value (profile_id, dimension, code, label, ordinal, definition, source)
VALUES (1, 'stage', 'at_total', 'Round nothing per line: round each document figure', 4, 'No line figure is rounded in its own right. Each of the document''s three figures is rounded once from its own exact sum, and the line figures shown are what allocating those document figures back over the lines produces. Because the three are rounded independently, a document produced this way can state a net, a tax and a gross that do not add up -- which is a thing a file can show.', 'seed')
ON CONFLICT (profile_id, dimension, code) DO UPDATE
   SET label = EXCLUDED.label,
       ordinal = EXCLUDED.ordinal,
       definition = EXCLUDED.definition
 WHERE policy_dimension_value.source = 'seed';

INSERT INTO policy_dimension_value (profile_id, dimension, code, label, ordinal, definition, source)
VALUES (1, 'stage', 'none_until_end', 'Round one figure for the whole document', 5, 'Only the grand total is rounded. The net total and the tax total are then produced by splitting that one rounded figure between them, so neither of them is rounded in its own right and either can sit a quantum away from where rounding it would have put it.', 'seed')
ON CONFLICT (profile_id, dimension, code) DO UPDATE
   SET label = EXCLUDED.label,
       ordinal = EXCLUDED.ordinal,
       definition = EXCLUDED.definition
 WHERE policy_dimension_value.source = 'seed';

INSERT INTO policy_dimension_value (profile_id, dimension, code, label, ordinal, definition, source)
VALUES (1, 'order', 'discount_then_tax', 'Discount first, then tax', 1, 'The discount is applied to the base and the tax to what is left. Where nothing rounds between the two, this cannot be told apart from the other order, because multiplication commutes.', 'seed')
ON CONFLICT (profile_id, dimension, code) DO UPDATE
   SET label = EXCLUDED.label,
       ordinal = EXCLUDED.ordinal,
       definition = EXCLUDED.definition
 WHERE policy_dimension_value.source = 'seed';

INSERT INTO policy_dimension_value (profile_id, dimension, code, label, ordinal, definition, source)
VALUES (1, 'order', 'tax_then_discount', 'Tax first, then discount', 2, 'The tax is applied to the base and the discount to the taxed amount. Where a rounding sits between the two, this gives a different answer from the other order, and the file can show which one was used.', 'seed')
ON CONFLICT (profile_id, dimension, code) DO UPDATE
   SET label = EXCLUDED.label,
       ordinal = EXCLUDED.ordinal,
       definition = EXCLUDED.definition
 WHERE policy_dimension_value.source = 'seed';

INSERT INTO policy_dimension_value (profile_id, dimension, code, label, ordinal, definition, source)
VALUES (1, 'allocation', 'largest_remainder', 'Give the spare quanta to the biggest leftovers', 1, 'Each part first takes the whole quanta inside its own exact value. The quanta left over go to the parts with the most left behind, and a tie between two parts is settled by which comes first in the document.', 'seed')
ON CONFLICT (profile_id, dimension, code) DO UPDATE
   SET label = EXCLUDED.label,
       ordinal = EXCLUDED.ordinal,
       definition = EXCLUDED.definition
 WHERE policy_dimension_value.source = 'seed';

INSERT INTO policy_dimension_value (profile_id, dimension, code, label, ordinal, definition, source)
VALUES (1, 'allocation', 'first_row', 'Put the whole residual on the first part', 2, 'Each part takes the whole quanta inside its own exact value and the entire leftover is added to the first one.', 'seed')
ON CONFLICT (profile_id, dimension, code) DO UPDATE
   SET label = EXCLUDED.label,
       ordinal = EXCLUDED.ordinal,
       definition = EXCLUDED.definition
 WHERE policy_dimension_value.source = 'seed';

INSERT INTO policy_dimension_value (profile_id, dimension, code, label, ordinal, definition, source)
VALUES (1, 'allocation', 'last_row', 'Put the whole residual on the last part', 3, 'Each part takes the whole quanta inside its own exact value and the entire leftover is added to the last one. This is what a system that reconciles as it goes and dumps the difference on the final line produces.', 'seed')
ON CONFLICT (profile_id, dimension, code) DO UPDATE
   SET label = EXCLUDED.label,
       ordinal = EXCLUDED.ordinal,
       definition = EXCLUDED.definition
 WHERE policy_dimension_value.source = 'seed';

INSERT INTO policy_dimension_value (profile_id, dimension, code, label, ordinal, definition, source)
VALUES (1, 'allocation', 'round_robin', 'Hand the spare quanta out one at a time', 4, 'Each part takes the whole quanta inside its own exact value, and the leftover is handed out one quantum at a time from the first part onwards, going round again if there is more of it than there are parts.', 'seed')
ON CONFLICT (profile_id, dimension, code) DO UPDATE
   SET label = EXCLUDED.label,
       ordinal = EXCLUDED.ordinal,
       definition = EXCLUDED.definition
 WHERE policy_dimension_value.source = 'seed';

-- The rule book: one row per thing a report is allowed to say, with what a
-- finding of that kind does NOT settle. A code with no active row here
-- produces no finding at all, on the very next run.

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-IN-NO-HEADER', 'The file has no header row.', 2, 'Every file this app reads begins with a header naming its nine columns. Without one, nothing in the file says which number is a quantity and which is a unit price, and this app will not assume an order.', 'Nothing was read, so nothing in this report is a statement about the figures in the file -- including any suggestion that they are wrong.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-IN-COLUMN-UNKNOWN', 'The header names a column this app does not read.', 2, 'A column outside the nine is ignored rather than guessed at. It is reported because a column somebody added on purpose is usually a column they expected to be used.', 'Whether the unknown column carried something that would have changed the answer is not settled: this app did not read it.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-IN-COLUMN-MISSING', 'The header is missing a column this app needs.', 2, 'All nine columns must be present, in any order. A missing column cannot be filled in with a default, because a blank discount and an absent discount column are different claims about the file.', 'Nothing after the header was read, so this report says nothing about the rows below it.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-IN-COLUMN-REPEATED', 'The header names the same column twice.', 2, 'Two columns with one name leave nothing in the file to say which of them a value belongs to.', 'Nothing after the header was read. Which of the two columns was meant is not something the file settles.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-IN-FIELD-COUNT', 'A row has a different number of columns from the header.', 2, 'A row whose columns do not line up with the header cannot be read without guessing which value belongs where, and a guess here would produce a confident answer about the wrong numbers.', 'This row took no part in the replay. Whether it agreed with the rest of the file is not settled.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-IN-UNTERMINATED-QUOTE', 'A double quote on a row is never closed.', 2, 'A quoted field that never closes leaves the end of the value undecided. This app anchors every finding at a physical row, so it refuses the row rather than swallowing the ones after it.', 'This row took no part in the replay, and nothing here says what it was meant to contain.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-IN-NOT-A-NUMBER', 'A column that has to be a number is not one.', 2, 'This app reads a plain decimal: an optional sign, digits, and up to six places after a point. A currency symbol, a thousands separator, an exponent or a space inside the number is refused rather than stripped, because two readers could disagree about what stripping it left behind.', 'This value took no part in the replay. What the counterparty meant by it is not something this app can settle.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-IN-TOO-MANY-PLACES', 'A number has more decimal places than this app carries.', 2, 'Amounts here are exact integers of a millionth of a unit. A figure written to more places than that would have to be rounded before the replay began, and a program whose subject is rounding must not round its own input: the answer would then be about its arithmetic rather than about yours.', 'This value took no part in the replay. Whether the places past the sixth mattered to the counterparty''s own arithmetic is not settled here.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-IN-RATIO-RANGE', 'A discount or a tax is outside the range a ratio can be in.', 2, 'A discount is between 0 and 1 and a tax between 0 and 10. A figure outside that is almost always a percentage written where a ratio was expected -- 10 rather than 0.1 -- and replaying it would produce an answer about a document nobody has.', 'This line took no part in the replay. Whether the column is a percentage throughout the file, or wrong on this row alone, is not settled here.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-IN-LINE-LABEL', 'The line column is neither a line number nor the word total.', 2, 'The line column says which line of the document a row is, or the word total for the row carrying what the document says about itself. Nothing else can be placed.', 'This row took no part in the replay.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-IN-LINE-REPEATED', 'Two rows claim the same line of the same document.', 2, 'A line number identifies a line. Two rows claiming one cannot both be replayed, and picking one of them would be picking at random.', 'The second row took no part in the replay. Which of the two the counterparty meant is not settled by the file.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-IN-TOTAL-REPEATED', 'A document has two total rows.', 2, 'A document states its own figures once. Two total rows cannot both be what it says.', 'The second total row took no part in the replay.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-IN-TOTAL-HAS-INPUTS', 'A total row carries a quantity, a price, a discount or a tax.', 2, 'A total row carries the figures the counterparty stated, not the ones the arithmetic starts from. A quantity on it would mean the document is a line of itself.', 'This row took no part in the replay, so the figures it stated were not compared against anything.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-IN-LINE-MISSING-INPUT', 'A line row has no quantity or no unit price.', 2, 'The arithmetic starts from the quantity and the unit price. A blank one cannot be taken as zero, because a line worth nothing and a line whose figure was not exported are different things.', 'This line took no part in the replay, so the figures on it were not compared against anything.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-IN-DOC-MISSING', 'A row names no document.', 2, 'Rows are grouped into documents by the doc column, and a row with a blank one belongs to nothing, so there is no total for it to be part of.', 'This row took no part in the replay.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-IN-NO-LINES', 'A document states figures but has no lines.', 2, 'A total with nothing under it gives the replay nothing to compute, so there is no candidate that could be right or wrong about it.', 'The figures this document states were not compared against anything. They are not thereby correct.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-IN-NO-FIGURES', 'A document states none of the counterparty''s figures.', 2, 'The replay works by computing what a candidate says a figure is and comparing it with what the counterparty said. A document with no stated figure cannot eliminate a single candidate.', 'This document did not narrow the answer at all, and its lines are not thereby agreed with.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-RP-SPACE-EMPTY', 'Every value of a dimension has been retired, so there was no space to search.', 1, 'The catalogue is the search space. With no value left in use on one of the five dimensions, the cross product is empty and no candidate was replayed at all.', 'Nothing here is a verdict about your figures. An empty result from an empty space says something about the catalogue and nothing about the counterparty.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-RP-SPACE-NARROWED', 'The catalogue has been narrowed, so the answer is conditional on the narrowing.', 4, 'Somebody has retired one or more catalogue values, which is a supported thing to do and often the right one. The report says so because a candidate outside the catalogue cannot survive and cannot be reported as refuted either.', 'Whether the counterparty''s real policy is among the values that were retired is not settled: this run never considered them.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-RP-INERT-DIMENSION', 'A dimension cannot change anything, and here is why.', 4, 'Some of the dimensions in the catalogue are inert under some of the stages: no file, however large, could ever tell their values apart, because they are the same arithmetic. This is proved from the shape of the calculation before anything is enumerated, and the tuples are collapsed before a single candidate is replayed.', 'This says the dimension cannot matter under the stages named, not that it cannot matter under the others. A run whose survivors include a stage where the dimension is live will say so separately.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-RP-REFUTED', 'A catalogue value was ruled out, and this is the figure that ruled it out.', 4, 'Every candidate carrying this value computes something other than what the file states, and the row named here is the one that refuted the most of them. It is a fact about the file, checkable by hand.', 'This is the row that refuted the largest number of the candidates carrying the value, not necessarily the row that refuted each one of them. It also says nothing about why the counterparty does not use that value.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-RP-DETERMINED', 'One value of a dimension is left standing.', 4, 'Every candidate with any other value of this dimension computes something the file contradicts. Within the catalogue, and given these figures, this is the only value left.', 'Only within the catalogue. If the counterparty''s real policy is outside it, the surviving value is the nearest label this app has and not their policy. And a dimension pinned down by one file can come unpinned by the next one, because a figure that never lands on a boundary never tests the boundary.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-RP-UNDETERMINED', 'A dimension has more than one value left and this file cannot separate them.', 3, 'More than one value of this dimension survives every figure supplied. They agree on this file and they will not agree forever: picking one of them is picking a member of a set, and it breaks the first time a figure lands on a boundary where they differ.', 'This does NOT say the values are equivalent. It says this file does not separate them. Which of them the counterparty uses is unsettled, and acting as though it were settled is exactly the error this line exists to prevent.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-RP-LISTS-DO-NOT-COMBINE', 'The per-dimension lists imply more policies than survived.', 4, 'What the report prints per dimension is a marginal: what is left of that dimension on its own. Every survivor is inside the rectangle those lists describe, but the rectangle is not inside the survivors, and this line is printed with both numbers whenever the lists imply combinations this file refuted. Reading one value out of each list and using the result is then reading a policy your own figures ruled out.', 'It does not say which combinations were refuted -- the surviving set is the list of the ones that were not -- and it says nothing about any policy outside the catalogue.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-RP-WITNESS', 'A document whose answer would narrow, or settle, an undetermined dimension.', 4, 'The row printed here is one this app has replayed under every candidate still standing, and they do not all agree about it. The answer key beside it is that replay: each figure the counterparty could send back, and every value of the dimension still possible if they send it. It says "settle" only where each answer leaves one value, and "narrow" where an answer leaves several.', 'It narrows the values named only among the candidates still standing, and only if the counterparty''s policy is in the catalogue at all. An answer that leaves several values has not settled the dimension, and the key says which ones it leaves rather than naming one of them.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-RP-NO-WITNESS-FOUND', 'The witness search found nothing.', 3, 'This app tries a fixed catalogue of probe documents built to land on the midpoints and to leave residuals behind, which is where candidates differ if they differ anywhere. On none of them does an answer the counterparty could give rule any of the remaining values out.', 'This is NOT a proof that no such document exists. It is a statement about a finite search. The cases where no witness can exist are the inert dimensions, and those are reported with their proof instead, never as a failed search.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-RP-THIN-EVIDENCE', 'There are too few figures here to name a policy.', 3, 'A handful of figures leaves a large part of the catalogue standing, and every member of that remainder reproduces them exactly. Naming one would be naming one at random. The report therefore lists what survives and refuses to call any of it the answer.', 'Nothing about the counterparty''s policy is settled here, in either direction. The candidates still standing are not thereby likely; they are simply untested.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-RP-NO-DISCRIMINATION', 'The figures eliminated nothing.', 3, 'Every candidate in the catalogue reproduces every figure in this file. That happens when the arithmetic never lands anywhere the candidates differ -- whole numbers, no discount, no tax -- and it means the file has separated nothing.', 'A file that eliminates nothing has told you nothing, and the survivors are the whole catalogue rather than an answer.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-RP-NO-EXACT-MATCH', 'Nothing in the catalogue reproduces the figures.', 1, 'No candidate matched every figure, so the counterparty is doing something this app''s five dimensions cannot express: a minimum charge, a tier, a proration, a per-jurisdiction tax rounding, a currency conversion, or a step the catalogue does not carry. The nearest candidate is reported instead of an empty list.', 'The nearest candidate is not the counterparty''s policy and is not offered as one. It is the member of a finite catalogue whose figures are closest, which is a different and much weaker thing.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-RP-RESIDUAL-FINGERPRINT', 'The nearest candidate''s errors have a shape.', 1, 'When nothing matches, what the nearest candidate got wrong is still informative: the set of differences is small and regular when the counterparty is doing one systematic thing, and scattered when they are doing several.', 'The shape of the differences suggests what is going on; it does not establish it. Two quite different policies can leave differences that look alike on a small file.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-RP-QUANTUM-OUTSIDE-SPACE', 'Every figure is a multiple of a step the catalogue does not carry.', 1, 'The largest amount dividing every figure in the file is computed exactly. When it is larger than any quantum in the catalogue, that is consistent with a counterparty who rounds to that step -- five-cent rounding, for instance, which no cross product of powers of ten contains.', 'That every figure is a multiple of a step is a fact about the file. That the counterparty ROUNDS to it is an inference, and a small file can be full of multiples of five cents by chance.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

INSERT INTO replay_rule (profile_id, code, title, tier, explanation, leaves_open, source)
VALUES (1, 'RW-RP-FIGURE-TOO-LARGE', 'A candidate produced a figure too large to hold.', 1, 'Amounts here are exact integers of a millionth of a unit in a sixty-four-bit whole number. A candidate whose figures leave that range is not compared against anything, and is counted as refuted rather than as a match.', 'Whether that candidate would have reproduced your figures is not settled: it was never compared. The inputs that produced it are almost certainly larger than this app is built for.', 'seed')
ON CONFLICT (profile_id, code) DO UPDATE
   SET title = EXCLUDED.title,
       tier = EXCLUDED.tier,
       explanation = EXCLUDED.explanation,
       leaves_open = EXCLUDED.leaves_open
 WHERE replay_rule.source = 'seed';

-- The six operational settings. Round numbers, drawn from nothing, labelled
-- in the interface as editable defaults with no source.

INSERT INTO replay_setting (profile_id, setting_key, label, unit, value_int, source)
VALUES (1, 'min_observations_to_name', 'Figures needed before a policy is named', 'figures', 5, 'seed')
ON CONFLICT (profile_id, setting_key) DO UPDATE
   SET label = EXCLUDED.label,
       unit = EXCLUDED.unit,
       value_int = EXCLUDED.value_int
 WHERE replay_setting.source = 'seed';

INSERT INTO replay_setting (profile_id, setting_key, label, unit, value_int, source)
VALUES (1, 'max_findings_per_report', 'Most findings one report carries', 'findings', 500, 'seed')
ON CONFLICT (profile_id, setting_key) DO UPDATE
   SET label = EXCLUDED.label,
       unit = EXCLUDED.unit,
       value_int = EXCLUDED.value_int
 WHERE replay_setting.source = 'seed';

INSERT INTO replay_setting (profile_id, setting_key, label, unit, value_int, source)
VALUES (1, 'max_input_rows', 'Most rows this app will read in one file', 'rows', 5000, 'seed')
ON CONFLICT (profile_id, setting_key) DO UPDATE
   SET label = EXCLUDED.label,
       unit = EXCLUDED.unit,
       value_int = EXCLUDED.value_int
 WHERE replay_setting.source = 'seed';

INSERT INTO replay_setting (profile_id, setting_key, label, unit, value_int, source)
VALUES (1, 'max_input_bytes', 'Largest file this app will read', 'bytes', 2000000, 'seed')
ON CONFLICT (profile_id, setting_key) DO UPDATE
   SET label = EXCLUDED.label,
       unit = EXCLUDED.unit,
       value_int = EXCLUDED.value_int
 WHERE replay_setting.source = 'seed';

INSERT INTO replay_setting (profile_id, setting_key, label, unit, value_int, source)
VALUES (1, 'witness_probe_budget', 'Probe documents the witness search may try', 'probes', 20000, 'seed')
ON CONFLICT (profile_id, setting_key) DO UPDATE
   SET label = EXCLUDED.label,
       unit = EXCLUDED.unit,
       value_int = EXCLUDED.value_int
 WHERE replay_setting.source = 'seed';

INSERT INTO replay_setting (profile_id, setting_key, label, unit, value_int, source)
VALUES (1, 'excerpt_chars', 'How much of a row is quoted back', 'characters', 160, 'seed')
ON CONFLICT (profile_id, setting_key) DO UPDATE
   SET label = EXCLUDED.label,
       unit = EXCLUDED.unit,
       value_int = EXCLUDED.value_int
 WHERE replay_setting.source = 'seed';
