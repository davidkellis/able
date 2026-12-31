using System;

static class Programs {
    public static Action<string[]> find(string name) => name switch {
        "empty" => _ => Out.line("hello"),
        "fib-j" => J.Fib.main, "fib-n" => N.Fib.main,
        "binarytrees-j" => J.BinaryTrees.main, "binarytrees-n" => N.BinaryTrees.main,
        "nbody-j" => J.NBody.main, "nbody-n" => N.NBody.main,
        "matrixmultiply-j" => J.MatrixMultiply.main, "matrixmultiply-n" => N.MatrixMultiply.main,
        "quicksort-j" => J.QuickSort.main, "quicksort-n" => N.QuickSort.main,
        "k_nucleotide-j" => J.KNucleotide.main, "k_nucleotide-n" => N.KNucleotide.main,
        "word_frequency-j" => J.WordFrequency.main, "word_frequency-n" => N.WordFrequency.main,
        "channel_rollup-j" => J.ChannelRollup.main, "channel_rollup-n" => N.ChannelRollup.main,
        "future_pipeline-n" => N.FuturePipeline.main,
        "nbody-x" => N.NBodyExpanded<N.Yes, N.Yes>.main, "nbody-y" => N.NBodyExpanded<N.No, N.Yes>.main,
        "nbody-z" => N.NBodyExpanded<N.No, N.No>.main, "nbody-w" => N.NBodyExpanded<N.Yes, N.No>.main, "nbody-s" => N.NBodySpans.main, "nbody-i" => N.NBodyInt<N.Yes>.main, "nbody-k" => N.NBodyInt<N.No>.main, "nbody-r" => N.NBodyRaw.main,
        "nbody-o" => N.NBodySpans.main, "matrixmultiply-o" => N.MatrixMultiplyOptimal.main, "quicksort-o" => N.QuickSortOptimal.main,
        _ => throw new ArgumentException(name),
    };
}

static class Bodies {
    const double pi = 3.141592653589793, day = 365.24;
    public const double solar = 4.0 * pi * pi;
    public static readonly double[][] data = {
        new[] { 0, 4.84143144246472090e+00, 8.34336671824457987e+00, 1.28943695621391310e+01, 1.53796971148509165e+01 },
        new[] { 0, -1.16032004402742839e+00, 4.12479856412430479e+00, -1.51111514016986312e+01, -2.59193146099879641e+01 },
        new[] { 0, -1.03622044471123109e-01, -4.03523417114321381e-01, -2.23307578892655734e-01, 1.79258772950371181e-01 },
        new[] { 0, 1.66007664274403694e-03 * day, -2.76742510726862411e-03 * day, 2.96460137564761618e-03 * day, 2.68067772490389322e-03 * day },
        new[] { 0, 7.69901118419740425e-03 * day, 4.99852801234917238e-03 * day, 2.37847173959480950e-03 * day, 1.62824170038242295e-03 * day },
        new[] { 0, -6.90460016972063023e-05 * day, 2.30417297573763929e-05 * day, -2.96589568540237556e-05 * day, -9.51592254519715870e-05 * day },
        new[] { solar, 9.54791938424326609e-04 * solar, 2.85885980666130812e-04 * solar, 4.36624404335156298e-05 * solar, 5.15138902046611451e-05 * solar },
    };
}
