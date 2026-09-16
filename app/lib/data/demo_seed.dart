// GENERATED from db/seed/demo.sql. Do not edit by hand.
//
// The three made-up settlement files the demonstration shows, byte for byte the
// ones db/seed/demo.sql stores. The findings are NOT here: the demonstration
// replays these files through the same Dart port the product's Go replay is
// tested against, so a sample can never become a fiction about what the app
// does.
//
// Every one of them is self-evidently fictional: the references start with
// DEMO-, the documents inside them are called SAMPLE-, and the interface keeps a
// SAMPLE banner up while they are on screen.

/// One made-up run: the file, and what it is called.
class DemoRun {
  const DemoRun({
    required this.reference,
    required this.title,
    required this.filename,
    required this.runDate,
    required this.source,
  });

  final String reference;
  final String title;
  final String filename;
  final String runDate;
  final String source;
}

/// The three samples, in the order the interface lists them.
const List<DemoRun> demoRuns = <DemoRun>[
  DemoRun(
    reference: 'DEMO-0001',
    title: 'Sample: a made-up settlement file whose figures nearly settle it',
    filename: 'sample-settlement.csv',
    runDate: '2026-02-09',
    source: 'doc,line,qty,unit_price,discount,tax,their_net,their_tax,their_gross'
        '\r\n'
        'SAMPLE-4417,1,3,19.99,0.125,0.0825,52.47,4.33,56.80'
        '\r\n'
        'SAMPLE-4417,2,7,4.255,0.05,0.0825,28.30,2.33,30.63'
        '\r\n'
        'SAMPLE-4417,total,,,,,80.77,6.66,87.43'
        '\r\n'
        'SAMPLE-4418,1,2,12.345,0.05,0.19,23.46,4.46,27.92'
        '\r\n'
        'SAMPLE-4418,2,5,0.335,0.125,0.19,1.47,0.28,1.75'
        '\r\n'
        'SAMPLE-4418,total,,,,,24.93,4.74,29.67'
        '\r\n',
  ),
  DemoRun(
    reference: 'DEMO-0002',
    title: 'Sample: three figures, which is not enough to name anything',
    filename: 'sample-thin.csv',
    runDate: '2026-02-09',
    source: 'doc,line,qty,unit_price,discount,tax,their_net,their_tax,their_gross'
        '\r\n'
        'SAMPLE-0002,1,1,10,0,0,10.00,0.00,10.00'
        '\r\n'
        'SAMPLE-0002,total,,,,,10.00,0.00,10.00'
        '\r\n',
  ),
  DemoRun(
    reference: 'DEMO-0003',
    title: 'Sample: a counterparty rounding to a step outside the catalogue',
    filename: 'sample-five-cent.csv',
    runDate: '2026-02-10',
    source: 'doc,line,qty,unit_price,discount,tax,their_net,their_tax,their_gross'
        '\r\n'
        'SAMPLE-9001,1,3,19.99,0.1,0.0825,53.95,4.50,58.45'
        '\r\n'
        'SAMPLE-9001,2,7,4.255,0,0.0825,29.80,2.45,32.25'
        '\r\n'
        'SAMPLE-9001,total,,,,,83.75,6.95,90.70'
        '\r\n'
        'SAMPLE-9002,1,2,12.345,0.05,0.19,23.45,4.45,27.90'
        '\r\n'
        'SAMPLE-9002,2,5,0.335,0.125,0.19,1.45,0.30,1.75'
        '\r\n'
        'SAMPLE-9002,total,,,,,24.90,4.75,29.65'
        '\r\n',
  ),
];
