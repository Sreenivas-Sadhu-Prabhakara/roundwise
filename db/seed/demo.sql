-- Demo seed: three made-up settlement files and the reports this app produced
-- for them, so a first run, a screenshot and the explainer's worked example have
-- something to show.
--
-- Applied ONLY when the server is started with --seed=demo, after the reference
-- seed. With no --seed=demo these tables stay empty.
--
-- Every row is self-evidently fictional: the references start with DEMO-, the
-- documents inside them are called SAMPLE-, the titles say so, and the interface
-- shows a SAMPLE marker while any of these rows are present. A demo row
-- presented as real is a false claim.
--
-- These rows are source = 'user'. They stand for somebody's own files, not for
-- shipped defaults, so the reference seed never treats them as its own.
--
-- The findings below are not typed out by hand. They are what backend/domain's
-- replay produces for the file stored beside them, and TestDemoSeed in
-- backend/store re-derives them from the stored bytes on every run: if the
-- replay changes and this file does not, the suite goes red rather than the
-- sample quietly becoming a fiction about what the app does.
--
-- Each finding's wording, its explanation and the sentence saying what it leaves
-- open are SELECTed out of replay_rule in this same transaction rather than
-- copied in here, so the sample can never disagree with the rule book it was
-- produced under.
--
-- The file text is written as its rows joined with char(13) || char(10), so that
-- the line endings are in the data and cannot be rewritten by an editor tidying
-- this file up.

INSERT INTO replay_run (profile_id, reference, title, filename, run_date, source_text,
                        row_count, finding_count, source)
VALUES (1, 'DEMO-0001', 'Sample: a made-up settlement file whose figures nearly settle it', 'sample-settlement.csv',
        '2026-02-09',
        'doc,line,qty,unit_price,discount,tax,their_net,their_tax,their_gross' || char(13) || char(10) ||
       'SAMPLE-4417,1,3,19.99,0.125,0.0825,52.47,4.33,56.80' || char(13) || char(10) ||
       'SAMPLE-4417,2,7,4.255,0.05,0.0825,28.30,2.33,30.63' || char(13) || char(10) ||
       'SAMPLE-4417,total,,,,,80.77,6.66,87.43' || char(13) || char(10) ||
       'SAMPLE-4418,1,2,12.345,0.05,0.19,23.46,4.46,27.92' || char(13) || char(10) ||
       'SAMPLE-4418,2,5,0.335,0.125,0.19,1.47,0.28,1.75' || char(13) || char(10) ||
       'SAMPLE-4418,total,,,,,24.93,4.74,29.67' || char(13) || char(10),
        7, 20, 'user')
ON CONFLICT (profile_id, reference) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 1, 'RW-RP-DETERMINED', 0, '',
       '', 'order', 4,
       '',
       'the operand order is discount_then_tax: every candidate with any other value was refuted by a figure in this file',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-DETERMINED'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 2, 'RW-RP-DETERMINED', 0, '',
       '', 'quantum', 4,
       '',
       'the rounding quantum is 0.01: every candidate with any other value was refuted by a figure in this file',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-DETERMINED'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 3, 'RW-RP-INERT-DIMENSION', 0, '',
       '', '', 4,
       '',
       'the catalogue''s cross product is 1600 tuples and 520 distinct functions. The other 1080 are the same arithmetic wearing a different label -- an operand order where nothing rounds between the two multiplications, or a residual allocation where no residual can exist -- and this app never reports them as separate answers',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-INERT-DIMENSION'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 4, 'RW-RP-INERT-DIMENSION', 0, '',
       '', 'allocation', 4,
       '',
       'the residual allocation is not exercised by anything that survived: every surviving candidate is after_discount and per_tax_component, and this stage rounds every line, so each document figure is the sum of figures that are already whole numbers of the quantum; a rounded total and the sum of the rounded parts cannot differ, so no residual exists to allocate',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-INERT-DIMENSION'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 5, 'RW-RP-UNDETERMINED', 0, '',
       '', 'stage', 3,
       '',
       'the quantisation stage is still one of after_discount, per_tax_component, and nothing in this file tells them apart',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-UNDETERMINED'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 6, 'RW-RP-UNDETERMINED', 0, '',
       '', 'mode', 3,
       '',
       'the rounding mode is still one of half_up, half_down, half_even, half_odd, and nothing in this file tells them apart',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-UNDETERMINED'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 7, 'RW-RP-WITNESS', 0, '',
       '', 'stage', 4,
       'WITNESS,1,2,0.015,0.125,0.19,,,',
       'one document would settle the quantisation stage. Ask the counterparty what they make of line 1''s their_tax: 0.00 means per_tax_component; 0.01 means after_discount. Any other figure refutes every one of the 8 candidates still standing, and those 8 are what this answer key was built from',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-WITNESS'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 8, 'RW-RP-WITNESS', 0, '',
       '', 'mode', 4,
       'WITNESS,1,1,0.005,0,0,,, ; WITNESS,2,1,0.015,0,0,,, ; WITNESS,3,1,0.005,0,0,,,',
       'one document would settle the rounding mode. Ask the counterparty what they make of the total row''s their_net: 0.01 means half_down; 0.02 means half_even; 0.03 means half_odd; 0.04 means half_up. Any other figure refutes every one of the 8 candidates still standing, and those 8 are what this answer key was built from',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-WITNESS'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 9, 'RW-RP-REFUTED', 2, 'SAMPLE-4417',
       'line 1', 'their_net', 4,
       'SAMPLE-4417,1,3,19.99,0.125,0.0825,52.47,4.33,56.80',
       'no candidate with operand order = tax_then_discount survives. This figure refuted 68 of the 80 of them: it states 52.47, and half_up / 0.0001 / after_discount / tax_then_discount / — computes 52.4738',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-REFUTED'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 10, 'RW-RP-REFUTED', 2, 'SAMPLE-4417',
       'line 1', 'their_net', 4,
       'SAMPLE-4417,1,3,19.99,0.125,0.0825,52.47,4.33,56.80',
       'no candidate with quantisation stage = at_total survives. This figure refuted 140 of the 160 of them: it states 52.47, and half_up / 0.0001 / at_total / — / largest_remainder computes 52.4738',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-REFUTED'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 11, 'RW-RP-REFUTED', 2, 'SAMPLE-4417',
       'line 1', 'their_net', 4,
       'SAMPLE-4417,1,3,19.99,0.125,0.0825,52.47,4.33,56.80',
       'no candidate with quantisation stage = none_until_end survives. This figure refuted 144 of the 160 of them: it states 52.47, and half_up / 0.0001 / none_until_end / — / largest_remainder computes 52.4738',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-REFUTED'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 12, 'RW-RP-REFUTED', 2, 'SAMPLE-4417',
       'line 1', 'their_net', 4,
       'SAMPLE-4417,1,3,19.99,0.125,0.0825,52.47,4.33,56.80',
       'no candidate with quantisation stage = per_line survives. This figure refuted 34 of the 40 of them: it states 52.47, and half_up / 0.0001 / per_line / — / — computes 52.4738',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-REFUTED'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 13, 'RW-RP-REFUTED', 2, 'SAMPLE-4417',
       'line 1', 'their_net', 4,
       'SAMPLE-4417,1,3,19.99,0.125,0.0825,52.47,4.33,56.80',
       'no candidate with rounding mode = away_from_zero survives. This figure refuted 61 of the 65 of them: it states 52.47, and away_from_zero / 0.0001 / per_line / — / — computes 52.4738',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-REFUTED'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 14, 'RW-RP-REFUTED', 2, 'SAMPLE-4417',
       'line 1', 'their_net', 4,
       'SAMPLE-4417,1,3,19.99,0.125,0.0825,52.47,4.33,56.80',
       'no candidate with rounding mode = ceiling survives. This figure refuted 61 of the 65 of them: it states 52.47, and ceiling / 0.0001 / per_line / — / — computes 52.4738',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-REFUTED'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 15, 'RW-RP-REFUTED', 2, 'SAMPLE-4417',
       'line 1', 'their_net', 4,
       'SAMPLE-4417,1,3,19.99,0.125,0.0825,52.47,4.33,56.80',
       'no candidate with rounding mode = floor survives. This figure refuted 54 of the 65 of them: it states 52.47, and floor / 0.0001 / per_line / — / — computes 52.4737',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-REFUTED'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 16, 'RW-RP-REFUTED', 2, 'SAMPLE-4417',
       'line 1', 'their_net', 4,
       'SAMPLE-4417,1,3,19.99,0.125,0.0825,52.47,4.33,56.80',
       'no candidate with rounding mode = toward_zero survives. This figure refuted 54 of the 65 of them: it states 52.47, and toward_zero / 0.0001 / per_line / — / — computes 52.4737',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-REFUTED'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 17, 'RW-RP-REFUTED', 2, 'SAMPLE-4417',
       'line 1', 'their_net', 4,
       'SAMPLE-4417,1,3,19.99,0.125,0.0825,52.47,4.33,56.80',
       'no candidate with rounding quantum = 0.0001 survives. This figure refuted 104 of the 104 of them: it states 52.47, and half_up / 0.0001 / per_line / — / — computes 52.4738',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-REFUTED'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 18, 'RW-RP-REFUTED', 2, 'SAMPLE-4417',
       'line 1', 'their_net', 4,
       'SAMPLE-4417,1,3,19.99,0.125,0.0825,52.47,4.33,56.80',
       'no candidate with rounding quantum = 0.001 survives. This figure refuted 104 of the 104 of them: it states 52.47, and half_up / 0.001 / per_line / — / — computes 52.474',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-REFUTED'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 19, 'RW-RP-REFUTED', 2, 'SAMPLE-4417',
       'line 1', 'their_net', 4,
       'SAMPLE-4417,1,3,19.99,0.125,0.0825,52.47,4.33,56.80',
       'no candidate with rounding quantum = 0.1 survives. This figure refuted 104 of the 104 of them: it states 52.47, and half_up / 0.1 / per_line / — / — computes 52.50',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-REFUTED'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 20, 'RW-RP-REFUTED', 2, 'SAMPLE-4417',
       'line 1', 'their_net', 4,
       'SAMPLE-4417,1,3,19.99,0.125,0.0825,52.47,4.33,56.80',
       'no candidate with rounding quantum = 1 survives. This figure refuted 104 of the 104 of them: it states 52.47, and half_up / 1 / per_line / — / — computes 52.00',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0001'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-REFUTED'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_run (profile_id, reference, title, filename, run_date, source_text,
                        row_count, finding_count, source)
VALUES (1, 'DEMO-0002', 'Sample: three figures, which is not enough to name anything', 'sample-thin.csv',
        '2026-02-09',
        'doc,line,qty,unit_price,discount,tax,their_net,their_tax,their_gross' || char(13) || char(10) ||
       'SAMPLE-0002,1,1,10,0,0,10.00,0.00,10.00' || char(13) || char(10),
        2, 12, 'user')
ON CONFLICT (profile_id, reference) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 1, 'RW-RP-INERT-DIMENSION', 0, '',
       '', '', 4,
       '',
       'the catalogue''s cross product is 1600 tuples and 520 distinct functions. The other 1080 are the same arithmetic wearing a different label -- an operand order where nothing rounds between the two multiplications, or a residual allocation where no residual can exist -- and this app never reports them as separate answers',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0002'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-INERT-DIMENSION'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 2, 'RW-RP-THIN-EVIDENCE', 0, '',
       '', '', 3,
       '',
       'this file states 3 figures and the least this app will name a policy from is 5. 520 of 520 candidates are still standing, and every one of them reproduces what you gave it',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0002'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-THIN-EVIDENCE'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 3, 'RW-RP-UNDETERMINED', 0, '',
       '', 'order', 3,
       '',
       'the operand order is still one of discount_then_tax, tax_then_discount, and nothing in this file tells them apart. Under at_total, none_until_end and per_line it cannot matter at all, so a survivor there carries none of those values',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0002'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-UNDETERMINED'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 4, 'RW-RP-UNDETERMINED', 0, '',
       '', 'stage', 3,
       '',
       'the quantisation stage is still one of per_line, after_discount, per_tax_component, at_total, none_until_end, and nothing in this file tells them apart',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0002'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-UNDETERMINED'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 5, 'RW-RP-UNDETERMINED', 0, '',
       '', 'allocation', 3,
       '',
       'the residual allocation is still one of largest_remainder, first_row, last_row, round_robin, and nothing in this file tells them apart. Under after_discount, per_line and per_tax_component it cannot matter at all, so a survivor there carries none of those values',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0002'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-UNDETERMINED'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 6, 'RW-RP-UNDETERMINED', 0, '',
       '', 'mode', 3,
       '',
       'the rounding mode is still one of half_up, half_down, half_even, half_odd, ceiling, floor, away_from_zero, toward_zero, and nothing in this file tells them apart',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0002'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-UNDETERMINED'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 7, 'RW-RP-UNDETERMINED', 0, '',
       '', 'quantum', 3,
       '',
       'the rounding quantum is still one of 0.0001, 0.001, 0.01, 0.1, 1, and nothing in this file tells them apart',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0002'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-UNDETERMINED'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 8, 'RW-RP-WITNESS', 0, '',
       '', 'order', 4,
       'WITNESS,1,1,0.005,0,0.05,,,',
       'one document would narrow the operand order. Ask the counterparty what they make of line 1''s their_gross: 0.00 leaves discount_then_tax, tax_then_discount or a candidate it cannot change; 0.005 leaves discount_then_tax, tax_then_discount or a candidate it cannot change; 0.0052 leaves discount_then_tax, tax_then_discount or a candidate it cannot change; 0.0053 leaves discount_then_tax, tax_then_discount or a candidate it cannot change; 0.006 leaves discount_then_tax, tax_then_discount or a candidate it cannot change; and 6 more answers, printed in full with the document below. Any other figure refutes every one of the 520 candidates still standing, and those 520 are what this answer key was built from',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0002'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-WITNESS'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 9, 'RW-RP-WITNESS', 0, '',
       '', 'stage', 4,
       'WITNESS,1,1,0.005,0,0,,,',
       'one document would narrow the quantisation stage. Ask the counterparty what they make of line 1''s their_tax: 0.00 leaves per_line, after_discount, per_tax_component, at_total or none_until_end; 0.01 means none_until_end; 0.10 means none_until_end; 1.00 means none_until_end. Any other figure refutes every one of the 520 candidates still standing, and those 520 are what this answer key was built from',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0002'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-WITNESS'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 10, 'RW-RP-WITNESS', 0, '',
       '', 'allocation', 4,
       'WITNESS,1,1,3.3333,0,0.1,,, ; WITNESS,2,1,7.7777,0,0.1,,, ; WITNESS,3,1,3.3333,0,0.1,,,',
       'one document would narrow the residual allocation. Ask the counterparty what they make of line 2''s their_tax: 0.00 leaves first_row, last_row, round_robin or a candidate it cannot change; 0.70 leaves first_row, last_row, round_robin or a candidate it cannot change; 0.77 leaves first_row, last_row, round_robin or a candidate it cannot change; 0.777 leaves first_row, last_row, round_robin or a candidate it cannot change; 0.7777 leaves first_row, last_row, round_robin or a candidate it cannot change; 0.7778 leaves largest_remainder, round_robin or a candidate it cannot change; and 4 more answers, printed in full with the document below. Any other figure refutes every one of the 520 candidates still standing, and those 520 are what this answer key was built from',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0002'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-WITNESS'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 11, 'RW-RP-WITNESS', 0, '',
       '', 'mode', 4,
       'WITNESS,1,1,0.005,0,0.05,,,',
       'one document would narrow the rounding mode. Ask the counterparty what they make of line 1''s their_gross: 0.00 leaves half_up, half_down, half_even, half_odd, floor or toward_zero; 0.005 leaves half_up, half_down, half_even, half_odd, floor or toward_zero; 0.0052 leaves half_down, half_even, floor or toward_zero; 0.0053 leaves half_up, half_odd, ceiling or away_from_zero; 0.006 leaves ceiling or away_from_zero; 0.01 leaves half_up, half_down, half_even, half_odd, ceiling or away_from_zero; 0.02 leaves ceiling or away_from_zero; 0.10 leaves ceiling or away_from_zero; and 3 more answers, printed in full with the document below. Any other figure refutes every one of the 520 candidates still standing, and those 520 are what this answer key was built from',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0002'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-WITNESS'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 12, 'RW-RP-WITNESS', 0, '',
       '', 'quantum', 4,
       'WITNESS,1,7,0.015,0,0.1,,,',
       'one document would settle the rounding quantum. Ask the counterparty what they make of line 1''s their_gross: 0.00 means 1; 0.10 means 0.1; 0.11 means 0.01; 0.115 means 0.001; 0.1155 means 0.0001; 0.116 means 0.001; 0.12 means 0.01; 0.13 means 0.01; 0.20 means 0.1; 0.30 means 0.1; 1.00 means 1; 2.00 means 1. Any other figure refutes every one of the 520 candidates still standing, and those 520 are what this answer key was built from',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0002'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-WITNESS'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_run (profile_id, reference, title, filename, run_date, source_text,
                        row_count, finding_count, source)
VALUES (1, 'DEMO-0003', 'Sample: a counterparty rounding to a step outside the catalogue', 'sample-five-cent.csv',
        '2026-02-10',
        'doc,line,qty,unit_price,discount,tax,their_net,their_tax,their_gross' || char(13) || char(10) ||
       'SAMPLE-9001,1,3,19.99,0.1,0.0825,53.95,4.50,58.45' || char(13) || char(10) ||
       'SAMPLE-9001,2,7,4.255,0,0.0825,29.80,2.45,32.25' || char(13) || char(10) ||
       'SAMPLE-9001,total,,,,,83.75,6.95,90.70' || char(13) || char(10) ||
       'SAMPLE-9002,1,2,12.345,0.05,0.19,23.45,4.45,27.90' || char(13) || char(10) ||
       'SAMPLE-9002,2,5,0.335,0.125,0.19,1.45,0.30,1.75' || char(13) || char(10) ||
       'SAMPLE-9002,total,,,,,24.90,4.75,29.65' || char(13) || char(10),
        7, 4, 'user')
ON CONFLICT (profile_id, reference) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 1, 'RW-RP-INERT-DIMENSION', 0, '',
       '', '', 4,
       '',
       'the catalogue''s cross product is 1600 tuples and 520 distinct functions. The other 1080 are the same arithmetic wearing a different label -- an operand order where nothing rounds between the two multiplications, or a residual allocation where no residual can exist -- and this app never reports them as separate answers',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0003'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-INERT-DIMENSION'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 2, 'RW-RP-NO-EXACT-MATCH', 0, '',
       '', '', 1,
       '',
       'no candidate reproduces every figure. The nearest is half_up / 0.01 / none_until_end / — / last_row, which reproduced 4 of 18 and is out by 0.28 in total',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0003'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-NO-EXACT-MATCH'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 3, 'RW-RP-QUANTUM-OUTSIDE-SPACE', 0, '',
       '', 'quantum', 1,
       '',
       'every one of the 18 figures in this file is an exact multiple of 0.05, and no quantum in the catalogue is 0.05. A counterparty rounding to 0.05 would produce figures exactly like these',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0003'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-QUANTUM-OUTSIDE-SPACE'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;

INSERT INTO replay_finding (profile_id, run_id, finding_no, rule_code, row_no, doc_ref,
                            line_label, field, tier, excerpt, detail,
                            rule_title, explanation, leaves_open)
SELECT 1, r.id, 4, 'RW-RP-RESIDUAL-FINGERPRINT', 0, '',
       '', '', 1,
       '',
       'what the nearest candidate got wrong has a shape. Its differences from your figures take {-0.04, -0.03, -0.02, -0.01, 0.00, 0.01, 0.02}',
       rr.title, rr.explanation, rr.leaves_open
  FROM replay_run r, replay_rule rr
 WHERE r.profile_id = 1 AND r.reference = 'DEMO-0003'
   AND rr.profile_id = 1 AND rr.code = 'RW-RP-RESIDUAL-FINGERPRINT'
ON CONFLICT (profile_id, run_id, finding_no) DO NOTHING;
