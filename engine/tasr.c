// tasr-bin model.tzf vad.onnx lang [live] < audio.f32le
// stdout: JSON-массивы слов (чистовой проход), по строке на кусок.
// С "live" добавляются строки "L <JSON-массив событий>" потокового режима.
#ifdef __linux__
#define _GNU_SOURCE
#include <sched.h>
#else
#include <sys/sysctl.h>
#endif
#include <stdio.h>
#include <string.h>
#include <unistd.h>
#include "tinyasr.h"

// fast_cores — сколько физических быстрых ядер: гипертрединг и
// энергоэффективные ядра только замедляют распознавание.
#ifdef __linux__
static int fast_cores(void) {
    cpu_set_t allowed;
    if (sched_getaffinity(0, sizeof allowed, &allowed) != 0) return 1;
    long best = 0;
    int cores = 0;
    for (int cpu = 0; cpu < CPU_SETSIZE; cpu++) {
        if (!CPU_ISSET(cpu, &allowed)) continue;
        char path[128];
        // Ядро считаем один раз: по первому из его потоков.
        int first = cpu;
        snprintf(path, sizeof path, "/sys/devices/system/cpu/cpu%d/topology/thread_siblings_list", cpu);
        FILE *f = fopen(path, "r");
        if (f) {
            if (fscanf(f, "%d", &first) != 1) first = cpu;
            fclose(f);
        }
        if (first != cpu && CPU_ISSET(first, &allowed)) continue;
        long freq = 0;
        snprintf(path, sizeof path, "/sys/devices/system/cpu/cpu%d/cpufreq/cpuinfo_max_freq", cpu);
        if ((f = fopen(path, "r"))) {
            if (fscanf(f, "%ld", &freq) != 1) freq = 0;
            fclose(f);
        }
        // Турбочастоты одинаковых ядер немного расходятся, поэтому допуск 15%.
        if (freq * 85 > best * 100) cores = 0;
        if (freq > best) best = freq;
        if (freq * 100 >= best * 85) cores++;
    }
    return cores > 0 ? cores : 1;
}
#else
static int fast_cores(void) {
    int cores = 1;
    size_t len = sizeof cores;
    sysctlbyname("hw.perflevel0.physicalcpu", &cores, &len, NULL, 0);
    return cores;
}
#endif

static void drain(tinyasr_file *f) {
    const char *j;
    while ((j = tinyasr_file_next(f))) puts(j);
}

int main(int argc, char **argv) {
    if (argc != 4 && !(argc == 5 && strcmp(argv[4], "live") == 0)) return 2;
    char err[512];
    tinyasr_models *m = tinyasr_load_file(argv[1], argv[2], err, sizeof err);
    if (!m) { fprintf(stderr, "%s\n", err); return 1; }
    tinyasr_set_threads(m, fast_cores());
    // Wider full-context search for the final text. Only fixed hints, never window contents.
    const unsigned beam = 8;
    const char *terms = strcmp(argv[3], "ru") == 0
        ? "Ghostty Claude Code Codex GitHub Git macOS Docker Python TypeScript JavaScript API JSON SQL" : NULL;
    tinyasr_file *f = tinyasr_file_new(m, argv[3], beam, err, sizeof err);
    if (!f) { fprintf(stderr, "%s\n", err); return 1; }
    if (terms) tinyasr_file_set_context(f, terms, NULL, NULL, 0);
    tinyasr_session *live = NULL;
    if (argc == 5) {
        live = tinyasr_session_new(m, argv[3], NULL, beam, 0, err, sizeof err);
        if (live && terms) tinyasr_session_set_context(live, terms, NULL, NULL, 0);
        if (!live) { fprintf(stderr, "%s\n", err); return 1; }
    }
    // read, а не fread: кусок нужен сразу, как пришёл, а не когда наберётся буфер.
    static float buf[16000];
    size_t have = 0;
    ssize_t got;
    while ((got = read(0, (char *)buf + have, sizeof buf - have)) > 0) {
        have += got;
        size_t n = have / sizeof(float);
        tinyasr_file_push(f, buf, n);
        drain(f);
        if (live) {
            const char *events = tinyasr_session_push(live, buf, n);
            if (events && strcmp(events, "[]") != 0) printf("L %s\n", events);
            fflush(stdout);
        }
        have -= n * sizeof(float);
        memmove(buf, buf + n, have);
    }
    tinyasr_file_finish(f);
    drain(f);
    if (live) {
        // Последняя фраза без паузы становится окончательной только здесь.
        const char *events = tinyasr_session_finish(live);
        if (events && strcmp(events, "[]") != 0) printf("L %s\n", events);
    }
    tinyasr_session_free(live);
    tinyasr_file_free(f);
    tinyasr_free(m);
    return 0;
}
