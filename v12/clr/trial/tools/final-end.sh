# final-end.sh: the final table: all 17 warm and whole, the noisy ones with more processes
cd /var/tmp/able-work/agents/net; rm -rf net7x; cp -r net7 net7x
Q="nbody mandelbrot distance_field matrixmultiply fasta_generation k_nucleotide reverse_complement quicksort"
M="fib monte_carlo_pi pidigits unicode_scalar_pipeline future_pipeline channel_rollup word_frequency"
bash final.sh fe1.out net7x --procs 7 --runs 8 $M
bash final.sh fe2.out net7x --procs 5 --runs 8 $Q binarytrees
bash final.sh fe3.out net7x --procs 3 --runs 4 sudoku
bash final.sh fe4.out net7x --procs 5 --whole $M $Q
bash final.sh fe5.out net7x --procs 3 --whole binarytrees sudoku
echo done > fe.done
