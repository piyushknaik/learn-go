import java.util.Random;

public class GCPressureDemo {

    static long totalChecksum = 0; // just to prove work happened, not to retain data

    public static void main(String[] args) {
        Runtime rt = Runtime.getRuntime();

        for (int i = 0; i < 100_000; i++) {
            byte[] chunk = new byte[1024 * 1024]; // 1MB
            process(chunk); // used and discarded — eligible for GC right after this call

            if (i % 500 == 0) {
                long usedMB = (rt.totalMemory() - rt.freeMemory()) / (1024 * 1024);
                System.out.println("Iter " + i + " | Used heap: " + usedMB + " MB | checksum=" + totalChecksum);
            }
        }
    }

    // Simulates real work on the data: fill it, then sum it.
    static void process(byte[] data) {
        Random rnd = new Random(42);
        rnd.nextBytes(data); // simulate "loading" data into the buffer

        long sum = 0;
        for (byte b : data) {
            sum += b;
        }
        totalChecksum += sum; // lightweight accumulator, not a reference to the array
    }
}