    import java.util.HashMap;
import java.util.Map;

public class CacheWarmupDemo {

    // A tiny "cache record" — simulates a small cached object
    static class CacheRecord {
        int id;
        long timestamp;
        boolean active;

        CacheRecord(int id, long timestamp, boolean active) {
            this.id = id;
            this.timestamp = timestamp;
            this.active = active;
        }
    }

    public static void main(String[] args) {
        Runtime rt = Runtime.getRuntime();
        rt.gc();
        long before = rt.totalMemory() - rt.freeMemory();

        int N = 5_000_000;
        Map<Integer, CacheRecord> cache = new HashMap<>(N);

        for (int i = 0; i < N; i++) {
            cache.put(i, new CacheRecord(i, System.nanoTime(), i % 2 == 0));
        }

        rt.gc();
        long after = rt.totalMemory() - rt.freeMemory();
        long used = after - before;

        System.out.println("Records cached: " + N);
        System.out.println("Heap used: " + (used / (1024 * 1024)) + " MB");
        System.out.println("Bytes per record (approx): " + (used / N));
    }
}