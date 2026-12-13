import 'dart:async';
import 'dart:convert';
import 'dart:math' as math;

import 'package:flutter/material.dart';

/// PerfBench — Flutter twin of the MeUI parity scene (1280x900).
/// Same geometry/text/animation: header, lazy 200-row list, 9 cards,
/// gradient panel with a moving box and progress fill.
void main(List<String> args) async {
  WidgetsFlutterBinding.ensureInitialized();
  double seconds = 0;
  bool uncappedHint = false;
  for (var i = 0; i < args.length; i++) {
    if (args[i] == '-seconds' && i + 1 < args.length) {
      seconds = double.tryParse(args[++i]) ?? 0;
    }
    if (args[i] == '-uncapped') uncappedHint = true;
    if (args[i] == '--shot' && i + 1 < args.length) {
      // Headless screenshot handled by the harness via window capture.
    }
  }
  runApp(PerfBenchApp(seconds: seconds, uncapped: uncappedHint));
}

class PerfBenchApp extends StatelessWidget {
  final double seconds;
  final bool uncapped;
  const PerfBenchApp({super.key, required this.seconds, required this.uncapped});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      debugShowCheckedModeBanner: false,
      home: PerfBenchHome(seconds: seconds, uncapped: uncapped),
    );
  }
}

class PerfBenchHome extends StatefulWidget {
  final double seconds;
  final bool uncapped;
  const PerfBenchHome({super.key, required this.seconds, required this.uncapped});

  @override
  State<PerfBenchHome> createState() => _PerfBenchHomeState();
}

class _PerfBenchHomeState extends State<PerfBenchHome>
    with SingleTickerProviderStateMixin {
  late final AnimationController _ctrl;
  final List<Duration> _wall = [];
  DateTime? _lastTick;
  DateTime? _t0;
  bool _done = false;
  int _frame = 0;

  static const _cards = <List<String>>[
    ['Revenue', '\$128,430', '+2.4% this week'],
    ['Latency p95', '42 ms', 'rolling 10 min'],
    ['Active users', '\$9,812', 'across 4 regions'],
    ['Deploys', '37', 'last 7 days'],
    ['Errors', '0.03%', 'budget 0.1%'],
    ['Cache hit', '98.2%', 'edge + origin'],
    ['Throughput', '812 rps', 'peak 1,204'],
    ['Queue depth', '128', 'oldest 42s'],
    ['Uptime', '99.98%', '30 days'],
  ];

  @override
  void initState() {
    super.initState();
    _ctrl = AnimationController(
      vsync: this,
      duration: const Duration(seconds: 10),
    )..repeat();
    _ctrl.addListener(_onTick);
  }

  void _onTick() {
    final now = DateTime.now();
    _t0 ??= now;
    if (_lastTick != null && widget.seconds > 0) {
      _wall.add(now.difference(_lastTick!));
    }
    _lastTick = now;
    _frame++;
    if (widget.seconds > 0 &&
        !_done &&
        now.difference(_t0!) >= Duration(milliseconds: (widget.seconds * 1000).round())) {
      _done = true;
      _report();
    }
    if (mounted) setState(() {});
  }

  void _report() {
    if (_wall.isEmpty) return;
    final sorted = [..._wall]..sort();
    double ms(Duration d) => d.inMicroseconds / 1000.0;
    final mean = sorted.fold<int>(0, (a, d) => a + d.inMicroseconds) /
        sorted.length /
        1000.0;
    double at(double p) => ms(sorted[(p * (sorted.length - 1)).round()]);
    final report = {
      'engine': 'flutter',
      'backend': 'impeller',
      'flutter': '3.50.3',
      'width': 1280,
      'height': 900,
      'seconds': widget.seconds,
      'uncapped': widget.uncapped,
      'wall_frame': {
        'mean_ms': mean,
        'p50_ms': at(0.5),
        'p95_ms': at(0.95),
        'p99_ms': at(0.99),
        'min_ms': ms(sorted.first),
        'max_ms': ms(sorted.last),
        'fps': mean > 0 ? 1000.0 / mean : 0,
        'frames': sorted.length,
      },
      'note': 'wall frame = animation-callback interval (build+layout+paint+present)',
    };
    // ignore: avoid_print
    print('PERFBENCH_JSON ${jsonEncode(report)}');
  }

  @override
  void dispose() {
    _ctrl.dispose();
    super.dispose();
  }

  Widget _card(String title, String big, String sub) {
    return Container(
      padding: const EdgeInsets.fromLTRB(16, 14, 16, 0),
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: const Color(0xFFD9D2C2)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(title,
              style: const TextStyle(
                  fontSize: 13, fontWeight: FontWeight.bold, color: Color(0xFF14243C))),
          const SizedBox(height: 4),
          Text(big,
              style: const TextStyle(
                  fontSize: 24, fontWeight: FontWeight.bold, color: Color(0xFF14243C))),
          const SizedBox(height: 6),
          Text(sub,
              style: const TextStyle(fontSize: 11, color: Color(0xFF6C7A89))),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final v = _ctrl.value;
    final phase = _frame * 0.045;
    final moveX = 40 + (math.sin(phase) * 0.5 + 0.5) * 640;
    final barW = 20 + (math.sin(phase * 0.7) * 0.5 + 0.5) * 700;
    final fpsText = _wall.length >= 20
        ? 'fps ${(1000.0 / (_wall.sublist(_wall.length - 20).fold<int>(0, (a, d) => a + d.inMicroseconds) / 20 / 1000.0)).toStringAsFixed(1)}'
        : 'fps —';

    return Scaffold(
      backgroundColor: const Color(0xFFF4F1EA),
      body: Column(
        children: [
          Container(
            height: 56,
            color: Colors.white,
            padding: const EdgeInsets.symmetric(horizontal: 20),
            child: Row(children: [
              const Text('PerfBench — parity scene',
                  style: TextStyle(
                      fontSize: 16,
                      fontWeight: FontWeight.bold,
                      color: Color(0xFF14243C))),
              const Spacer(),
              Text(fpsText,
                  style: const TextStyle(fontSize: 13, color: Color(0xFF5A6B7C))),
            ]),
          ),
          Expanded(
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                SizedBox(
                  width: 470,
                  child: ListView.builder(
                    padding: const EdgeInsets.fromLTRB(20, 20, 20, 0),
                    itemExtent: 56,
                    itemCount: 200,
                    itemBuilder: (context, i) {
                      return Container(
                        decoration: const BoxDecoration(
                          color: Colors.white,
                          border: Border(
                              bottom: BorderSide(color: Color(0xFFEDE7DA))),
                        ),
                        padding: const EdgeInsets.symmetric(horizontal: 14),
                        child: Row(children: [
                          Expanded(
                            child: Column(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              mainAxisAlignment: MainAxisAlignment.center,
                              children: [
                                Text('Row ${i.toString().padLeft(3, '0')} — parity item',
                                    maxLines: 1,
                                    overflow: TextOverflow.ellipsis,
                                    style: const TextStyle(
                                        fontSize: 14,
                                        fontWeight: FontWeight.bold,
                                        color: Color(0xFF14243C))),
                                Text('subtitle for row ${i.toString().padLeft(3, '0')}',
                                    maxLines: 1,
                                    overflow: TextOverflow.ellipsis,
                                    style: const TextStyle(
                                        fontSize: 11, color: Color(0xFF6C7A89))),
                              ],
                            ),
                          ),
                          Text('${i % 97}',
                              style: const TextStyle(
                                  fontSize: 13,
                                  fontWeight: FontWeight.bold,
                                  color: Color(0xFF2C7BB6))),
                        ]),
                      );
                    },
                  ),
                ),
                Expanded(
                  child: Padding(
                    padding: const EdgeInsets.fromLTRB(4, 20, 20, 0),
                    child: Column(
                      children: [
                        for (var r = 0; r < 3; r++)
                          Padding(
                            padding: EdgeInsets.only(bottom: r == 2 ? 0 : 12),
                            child: Row(
                              children: [
                                for (var c = 0; c < 3; c++)
                                  Expanded(
                                    child: Padding(
                                      padding: EdgeInsets.only(
                                          right: c == 2 ? 0 : 12),
                                      child: SizedBox(
                                        height: 110,
                                        child: _card(_cards[r * 3 + c][0],
                                            _cards[r * 3 + c][1],
                                            _cards[r * 3 + c][2]),
                                      ),
                                    ),
                                  ),
                              ],
                            ),
                          ),
                        const SizedBox(height: 22),
                        Container(
                          height: 150,
                          decoration: BoxDecoration(
                            borderRadius: BorderRadius.circular(14),
                            gradient: const LinearGradient(
                              begin: Alignment.topCenter,
                              end: Alignment.bottomCenter,
                              colors: [Color(0xFF7FC0E8), Color(0xFFEAF7FC)],
                            ),
                          ),
                          child: Stack(children: [
                            const Padding(
                              padding: EdgeInsets.fromLTRB(20, 16, 0, 0),
                              child: Text('Gradient + moving box',
                                  style: TextStyle(
                                      fontSize: 13,
                                      fontWeight: FontWeight.bold,
                                      color: Color(0xFF14243C))),
                            ),
                            Positioned(
                              left: moveX,
                              top: 52,
                              child: Container(
                                width: 72,
                                height: 64,
                                decoration: BoxDecoration(
                                  color: const Color(0xFFE4529E),
                                  borderRadius: BorderRadius.circular(10),
                                ),
                              ),
                            ),
                            Positioned(
                              left: 20,
                              right: 20,
                              bottom: 16,
                              child: ClipRRect(
                                borderRadius: BorderRadius.circular(3),
                                child: Stack(children: [
                                  Container(height: 6, color: const Color(0xFFBFD9E8)),
                                  Container(
                                      height: 6,
                                      width: barW,
                                      color: const Color(0xFF2C7BB6)),
                                ]),
                              ),
                            ),
                          ]),
                        ),
                        const SizedBox(height: 16),
                        const Align(
                          alignment: Alignment.centerLeft,
                          child: Text(
                              'Virtualised list (200 rows) · 9 cards · gradient · moving highlight',
                              style: TextStyle(
                                  fontSize: 12, color: Color(0xFF6C7A89))),
                        ),
                        Align(
                          alignment: Alignment.centerLeft,
                          child: Text('frame $_frame',
                              style: const TextStyle(
                                  fontSize: 12, color: Color(0xFF6C7A89))),
                        ),
                      ],
                    ),
                  ),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}
