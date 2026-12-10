/* Able's POSIX kernel. No Able evaluation or nominal values cross this ABI. */
#include <jni.h>
#include <dirent.h>
#include <errno.h>
#include <fcntl.h>
#include <signal.h>
#include <spawn.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/ioctl.h>
#include <sys/stat.h>
#include <sys/syscall.h>
#include <sys/wait.h>
#include <termios.h>
#include <unistd.h>

static const char *error_kind(int code) {
    switch (code) {
    case ENOENT: return "NotFound";
    case EACCES: case EPERM: return "PermissionDenied";
    case EEXIST: return "AlreadyExists";
    case ENOTEMPTY: return "DirectoryNotEmpty";
    case EISDIR: return "IsADirectory";
    case ENOTDIR: return "NotADirectory";
    case EINVAL: return "InvalidInput";
    case EPIPE: return "BrokenPipe";
    case ENOTTY: case ENOSYS: case ENOTSUP: return "Unsupported";
    case ETIMEDOUT: return "TimedOut";
    default: return "Other";
    }
}
static jstring utf8(JNIEnv *env, const char *text) {
    jsize size = (jsize)strlen(text);
    jbyteArray bytes = (*env)->NewByteArray(env, size);
    if (!bytes) return NULL;
    (*env)->SetByteArrayRegion(env, bytes, 0, size, (const jbyte *)text);
    jclass string = (*env)->FindClass(env, "java/lang/String");
    jclass charset = (*env)->FindClass(env, "java/nio/charset/StandardCharsets");
    if (!string || !charset) return NULL;
    jfieldID field = (*env)->GetStaticFieldID(env, charset, "UTF_8", "Ljava/nio/charset/Charset;");
    jmethodID make = (*env)->GetMethodID(env, string, "<init>", "([BLjava/nio/charset/Charset;)V");
    if (!field || !make) return NULL;
    return (*env)->NewObject(env, string, make, bytes, (*env)->GetStaticObjectField(env, charset, field));
}
static void fail(JNIEnv *env, int code) {
    if ((*env)->ExceptionCheck(env)) return;
    jclass type = (*env)->FindClass(env, "able/prog/NativeOS$Failure");
    if (!type) return;
    jmethodID make = (*env)->GetMethodID(env, type, "<init>", "(Ljava/lang/String;Ljava/lang/String;)V");
    if (!make) return;
    jstring kind = (*env)->NewStringUTF(env, error_kind(code));
    jstring message = utf8(env, strerror(code));
    if (kind && message) (*env)->Throw(env, (*env)->NewObject(env, type, make, kind, message));
}
static char *cstring(JNIEnv *env, jbyteArray bytes) {
    jsize size = (*env)->GetArrayLength(env, bytes);
    char *text = malloc((size_t)size+1);
    if (!text) { fail(env, ENOMEM); return NULL; }
    (*env)->GetByteArrayRegion(env, bytes, 0, size, (jbyte *)text);
    if ((*env)->ExceptionCheck(env)) { free(text); return NULL; }
    if (memchr(text, 0, (size_t)size)) { free(text); fail(env, EINVAL); return NULL; }
    text[size] = 0; return text;
}
static void free_vector(char **strings) {
    if (strings) { for (size_t i = 0; strings[i]; i++) free(strings[i]); free(strings); }
}
static char **vector(JNIEnv *env, jobjectArray array) {
    jsize size = (*env)->GetArrayLength(env, array);
    char **strings = calloc((size_t)size+1, sizeof(char *));
    if (!strings) { fail(env, ENOMEM); return NULL; }
    for (jsize i = 0; i < size; i++) {
        jbyteArray item = (*env)->GetObjectArrayElement(env, array, i);
        if (!item || !(strings[i] = cstring(env, item))) { free_vector(strings); return NULL; }
        (*env)->DeleteLocalRef(env, item);
    }
    return strings;
}
static jfieldID optional_field(JNIEnv *env, jclass cls, const char *name, const char *signature) {
    jfieldID field = (*env)->GetFieldID(env, cls, name, signature);
    if (field) return field;
    jthrowable problem = (*env)->ExceptionOccurred(env);
    (*env)->ExceptionClear(env);
    jclass missing = (*env)->FindClass(env, "java/lang/NoSuchFieldError");
    if (problem && missing && !(*env)->IsInstanceOf(env, problem, missing)) (*env)->Throw(env, problem);
    if (problem) (*env)->DeleteLocalRef(env, problem);
    if (missing) (*env)->DeleteLocalRef(env, missing);
    return NULL;
}
static int descriptor(JNIEnv *env, jobject object, int depth) {
    if (!object || depth > 12) return -1;
    jclass fdclass = (*env)->FindClass(env, "java/io/FileDescriptor");
    if (!fdclass) return -1;
    if ((*env)->IsInstanceOf(env, object, fdclass)) {
        jfieldID field = (*env)->GetFieldID(env, fdclass, "fd", "I");
        return field ? (*env)->GetIntField(env, object, field) : -1;
    }
    jclass cls = (*env)->GetObjectClass(env, object);
    const char *names[] = {"fd", "channel", "ch", "ch", "in", "out"};
    const char *types[] = {"Ljava/io/FileDescriptor;", "Ljava/nio/channels/FileChannel;", "Ljava/nio/channels/ReadableByteChannel;", "Ljava/nio/channels/WritableByteChannel;", "Ljava/io/InputStream;", "Ljava/io/OutputStream;"};
    int result = -1;
    for (int i = 0; i < 6 && result < 0 && !(*env)->ExceptionCheck(env); i++) {
        jfieldID field = optional_field(env, cls, names[i], types[i]);
        if (field) {
            jobject nested = (*env)->GetObjectField(env, object, field);
            result = descriptor(env, nested, depth+1);
            if (nested) (*env)->DeleteLocalRef(env, nested);
        }
    }
    (*env)->DeleteLocalRef(env, cls); (*env)->DeleteLocalRef(env, fdclass);
    return result;
}
JNIEXPORT jint JNICALL Java_able_prog_NativeOS_descriptor0(JNIEnv *env, jclass cls, jobject object) { return descriptor(env, object, 0); }
/* A regular file's channel does its IO on the calling virtual thread. It must
 * not close itself when that thread is interrupted: Able cancellation is a
 * request, and the BlockingIO workers used for other files never see it. */
JNIEXPORT jboolean JNICALL Java_able_prog_NativeOS_directFile0(JNIEnv *env, jclass cls, jobject channel) {
    int fd = descriptor(env, channel, 0);
    struct stat info;
    if (fd < 0 || (*env)->ExceptionCheck(env) || fstat(fd, &info) < 0 || !S_ISREG(info.st_mode)) return JNI_FALSE;
    jclass impl = (*env)->FindClass(env, "sun/nio/ch/FileChannelImpl");
    jmethodID method = impl ? (*env)->GetMethodID(env, impl, "setUninterruptible", "()V") : NULL;
    if (!method || !(*env)->IsInstanceOf(env, channel, impl)) { (*env)->ExceptionClear(env); return JNI_FALSE; }
    (*env)->CallVoidMethod(env, channel, method);
    if ((*env)->ExceptionCheck(env)) { (*env)->ExceptionClear(env); return JNI_FALSE; }
    return JNI_TRUE;
}
static jobject channel(JNIEnv *env, int fd, const char *name) {
    jclass fdclass = (*env)->FindClass(env, "java/io/FileDescriptor");
    jclass providerclass = (*env)->FindClass(env, "java/nio/channels/spi/SelectorProvider");
    jclass channelclass = (*env)->FindClass(env, name);
    if (!fdclass || !providerclass || !channelclass) return NULL;
    jmethodID makefd = (*env)->GetMethodID(env, fdclass, "<init>", "()V");
    jfieldID fdfield = (*env)->GetFieldID(env, fdclass, "fd", "I");
    jmethodID getprovider = (*env)->GetStaticMethodID(env, providerclass, "provider", "()Ljava/nio/channels/spi/SelectorProvider;");
    jmethodID make = (*env)->GetMethodID(env, channelclass, "<init>", "(Ljava/nio/channels/spi/SelectorProvider;Ljava/io/FileDescriptor;)V");
    if (!makefd || !fdfield || !getprovider || !make) return NULL;
    jobject descriptor = (*env)->NewObject(env, fdclass, makefd);
    if (!descriptor) return NULL;
    (*env)->SetIntField(env, descriptor, fdfield, fd);
    jobject provider = (*env)->CallStaticObjectMethod(env, providerclass, getprovider);
    return (*env)->ExceptionCheck(env) ? NULL : (*env)->NewObject(env, channelclass, make, provider, descriptor);
}
JNIEXPORT jobject JNICALL Java_able_prog_NativeOS_source0(JNIEnv *env, jclass cls, jint fd) { return channel(env, fd, "sun/nio/ch/SourceChannelImpl"); }
JNIEXPORT jobject JNICALL Java_able_prog_NativeOS_sink0(JNIEnv *env, jclass cls, jint fd) { return channel(env, fd, "sun/nio/ch/SinkChannelImpl"); }
JNIEXPORT void JNICALL Java_able_prog_NativeOS_close0(JNIEnv *env, jclass cls, jint fd) { if (fd >= 0 && close(fd) < 0 && errno != EINTR) fail(env, errno); }
JNIEXPORT void JNICALL Java_able_prog_NativeOS_append0(JNIEnv *env, jclass cls, jint fd) {
    int flags = fcntl(fd, F_GETFL);
    if (flags < 0 || fcntl(fd, F_SETFL, flags | O_APPEND) < 0) fail(env, errno);
}

JNIEXPORT jlongArray JNICALL Java_able_prog_NativeOS_stat0(JNIEnv *env, jclass cls, jbyteArray path) {
    char *text = cstring(env, path);
    if (!text) return NULL;
    struct stat info;
    int status; do { status = stat(text, &info); } while (status < 0 && errno == EINTR);
    int error = errno; free(text);
    if (status < 0) { fail(env, error); return NULL; }
    /* Unsigned arithmetic preserves the reference's int64 millisecond wrap. */
    jlong modified = (jlong)((uint64_t)info.st_mtim.tv_sec * 1000 + (uint64_t)info.st_mtim.tv_nsec / 1000000);
    jlong values[4] = {(jlong)info.st_size, S_ISDIR(info.st_mode) ? 1 : 0, S_ISREG(info.st_mode) ? 1 : 0, modified};
    jlongArray result = (*env)->NewLongArray(env, 4);
    if (result) (*env)->SetLongArrayRegion(env, result, 0, 4, values);
    return result;
}

/* One atomic open preserves all access/create/truncate/append combinations,
 * including O_RDONLY|O_TRUNC, which Java's public open options cannot express.
 * The adopted channel then performs normal JVM IO with the owned descriptor. */
/* One directory listing with the entry kinds readdir already reports (lstat
 * only for DT_UNKNOWN), without "." and "..". Each entry is a kind byte (1
 * directory, 2 regular file, 4 symbolic link, 0 other), the name, then NUL.
 * Any failure returns NULL without an exception: the caller then lists the
 * directory through the JDK for its exact error. opendir uses O_DIRECTORY and
 * O_NONBLOCK, so this never waits on a FIFO. */
JNIEXPORT jbyteArray JNICALL Java_able_prog_NativeOS_listDirectory0(JNIEnv *env, jclass cls, jbyteArray path) {
    char *text = cstring(env, path);
    if (!text) { (*env)->ExceptionClear(env); return NULL; }
    DIR *dir = opendir(text);
    free(text);
    if (!dir) return NULL;
    size_t size = 0, capacity = 4096;
    char *data = malloc(capacity);
    struct dirent *entry;
    int failed = data == NULL;
    while (!failed) {
        errno = 0;
        if (!(entry = readdir(dir))) { failed = errno != 0; break; }
        const char *name = entry->d_name;
        if (name[0] == '.' && (name[1] == 0 || (name[1] == '.' && name[2] == 0))) continue;
        unsigned char type = entry->d_type;
        if (type == DT_UNKNOWN) {
            struct stat info;
            if (fstatat(dirfd(dir), name, &info, AT_SYMLINK_NOFOLLOW) < 0) { failed = 1; break; }
            type = S_ISDIR(info.st_mode) ? DT_DIR : S_ISREG(info.st_mode) ? DT_REG : S_ISLNK(info.st_mode) ? DT_LNK : DT_UNKNOWN;
        }
        size_t length = strlen(name);
        if (size + length + 2 > capacity) {
            while (size + length + 2 > capacity) capacity *= 2;
            char *grown = capacity > 0x7fffffff ? NULL : realloc(data, capacity);
            if (!grown) { failed = 1; break; }
            data = grown;
        }
        data[size++] = (char)(type == DT_DIR ? 1 : type == DT_REG ? 2 : type == DT_LNK ? 4 : 0);
        memcpy(data + size, name, length + 1);
        size += length + 1;
    }
    closedir(dir);
    jbyteArray result = failed ? NULL : (*env)->NewByteArray(env, (jsize)size);
    if (result) (*env)->SetByteArrayRegion(env, result, 0, (jsize)size, (const jbyte *)data);
    free(data);
    if (!result) (*env)->ExceptionClear(env);
    return result;
}

JNIEXPORT jobject JNICALL Java_able_prog_NativeOS_openFile0(JNIEnv *env, jclass cls, jbyteArray path, jboolean readable, jboolean writable, jboolean append, jboolean create, jboolean truncate, jint mode) {
    char *text = cstring(env, path);
    if (!text) return NULL;
    int flags = writable ? (readable ? O_RDWR : O_WRONLY) : O_RDONLY;
    if (append) flags |= O_APPEND;
    if (create) flags |= O_CREAT;
    if (truncate) flags |= O_TRUNC;
    mode_t permissions = ((uint32_t)mode & 0777) |
        (((uint32_t)mode & (1U << 23)) ? S_ISUID : 0) |
        (((uint32_t)mode & (1U << 22)) ? S_ISGID : 0) |
        (((uint32_t)mode & (1U << 20)) ? S_ISVTX : 0);
    int fd; do { fd = open(text, flags | O_CLOEXEC, permissions); } while (fd < 0 && errno == EINTR);
    if (fd < 0) { int error = errno; free(text); fail(env, error); return NULL; }
    jclass descriptor_class = (*env)->FindClass(env, "java/io/FileDescriptor");
    jclass channel_class = (*env)->FindClass(env, "sun/nio/ch/FileChannelImpl");
    if (!descriptor_class || !channel_class) goto failure;
    jmethodID make_fd = (*env)->GetMethodID(env, descriptor_class, "<init>", "()V");
    jfieldID fd_field = (*env)->GetFieldID(env, descriptor_class, "fd", "I");
    if (!make_fd || !fd_field) goto failure;
    jmethodID make = (*env)->GetStaticMethodID(env, channel_class, "open", "(Ljava/io/FileDescriptor;Ljava/lang/String;ZZZZLjava/io/Closeable;)Ljava/nio/channels/FileChannel;");
    int with_sync = 1;
    if (!make) {
        jthrowable problem = (*env)->ExceptionOccurred(env);
        (*env)->ExceptionClear(env);
        jclass missing = (*env)->FindClass(env, "java/lang/NoSuchMethodError");
        if (!missing || !problem || !(*env)->IsInstanceOf(env, problem, missing)) {
            if (problem) (*env)->Throw(env, problem);
            goto failure;
        }
        make = (*env)->GetStaticMethodID(env, channel_class, "open", "(Ljava/io/FileDescriptor;Ljava/lang/String;ZZZLjava/io/Closeable;)Ljava/nio/channels/FileChannel;");
        with_sync = 0;
    }
    if (!make) goto failure;
    jobject descriptor = (*env)->NewObject(env, descriptor_class, make_fd);
    if (!descriptor) goto failure;
    (*env)->SetIntField(env, descriptor, fd_field, fd);
    jstring name = utf8(env, text);
    if (!name) goto failure;
    jobject channel = with_sync ? (*env)->CallStaticObjectMethod(env, channel_class, make, descriptor, name, readable, writable, JNI_FALSE, JNI_FALSE, NULL) :
        (*env)->CallStaticObjectMethod(env, channel_class, make, descriptor, name, readable, writable, JNI_FALSE, NULL);
    if (!channel || (*env)->ExceptionCheck(env)) goto failure;
    free(text); return channel;
failure:
    close(fd); free(text); return NULL;
}

/* Reopening a nonblocking pipe/terminal gives the child a blocking description
 * without changing the parent's virtual-thread channel flags. Regular files
 * remain dup'd so their current offset and append flags are shared. */
static int child_descriptor(int fd) {
    int flags = fcntl(fd, F_GETFL);
    if (flags < 0) return -1;
    struct stat info;
    if (fstat(fd, &info) < 0) return -1;
    if ((flags & O_NONBLOCK) && (S_ISFIFO(info.st_mode) || S_ISCHR(info.st_mode))) {
        char path[64]; snprintf(path, sizeof path, "/proc/self/fd/%d", fd);
        return open(path, (flags & O_ACCMODE) | O_NOCTTY | O_CLOEXEC);
    }
    if (flags & O_NONBLOCK) { errno = ENOTSUP; return -1; }
    return fcntl(fd, F_DUPFD_CLOEXEC, 3);
}
JNIEXPORT jintArray JNICALL Java_able_prog_NativeOS_spawn0(JNIEnv *env, jclass cls, jbyteArray file, jobjectArray args, jobjectArray vars, jbyteArray cwd, jintArray stdio) {
    char *executable = NULL, *directory = NULL; char **arguments = NULL, **environment = NULL;
    int pairs[3][2] = {{-1,-1},{-1,-1},{-1,-1}}, supplied[3] = {-1,-1,-1};
    jint fds[3]; pid_t pid = -1; int pidfd = -1, error = 0;
    posix_spawn_file_actions_t actions; posix_spawnattr_t attributes;
    int have_actions = 0, have_attributes = 0;
    executable = cstring(env, file); if (!executable) goto cleanup;
    directory = cstring(env, cwd); if (!directory) goto cleanup;
    arguments = vector(env, args); if (!arguments) goto cleanup;
    environment = vector(env, vars); if (!environment) goto cleanup;
    if ((*env)->GetArrayLength(env, stdio) != 3) { error = EINVAL; goto cleanup; }
    (*env)->GetIntArrayRegion(env, stdio, 0, 3, fds);
    if ((*env)->ExceptionCheck(env)) goto cleanup;
    error = posix_spawn_file_actions_init(&actions); if (error) goto cleanup; have_actions = 1;
    error = posix_spawnattr_init(&attributes); if (error) goto cleanup; have_attributes = 1;
    sigset_t defaults, mask; sigfillset(&defaults); sigemptyset(&mask);
    error = posix_spawnattr_setsigdefault(&attributes, &defaults); if (error) goto cleanup;
    error = posix_spawnattr_setsigmask(&attributes, &mask); if (error) goto cleanup;
    error = posix_spawnattr_setflags(&attributes, POSIX_SPAWN_SETSIGDEF | POSIX_SPAWN_SETSIGMASK); if (error) goto cleanup;
    error = posix_spawn_file_actions_addchdir_np(&actions, directory); if (error) goto cleanup;
    for (int i = 0; i < 3; i++) {
        int child;
        if (fds[i] < 0) {
            if (pipe2(pairs[i], O_CLOEXEC) < 0) { error = errno; goto cleanup; }
            for (int j = 0; j < 2; j++) {
                if (pairs[i][j] < 3) {
                    int copy = fcntl(pairs[i][j], F_DUPFD_CLOEXEC, 3);
                    if (copy < 0) { error = errno; goto cleanup; }
                    close(pairs[i][j]); pairs[i][j] = copy;
                }
            }
            child = pairs[i][i == 0 ? 0 : 1];
        } else {
            supplied[i] = child_descriptor(fds[i]);
            if (supplied[i] < 0) { error = errno; goto cleanup; }
            child = supplied[i];
        }
        error = posix_spawn_file_actions_adddup2(&actions, child, i); if (error) goto cleanup;
    }
    /* Match the process API's explicit stdio inheritance: no other descriptor
     * is an advertised child capability, even if foreign code cleared CLOEXEC. */
    error = posix_spawn_file_actions_addclosefrom_np(&actions, 3); if (error) goto cleanup;
    error = posix_spawn(&pid, executable, &actions, &attributes, arguments, environment);
    if (error) goto cleanup;
#ifdef SYS_pidfd_open
    pidfd = (int)syscall(SYS_pidfd_open, pid, 0);
#endif
    {
        jint result[5] = {pid, pairs[0][1], pairs[1][0], pairs[2][0], pidfd};
        jintArray array = (*env)->NewIntArray(env, 5);
        if (array) (*env)->SetIntArrayRegion(env, array, 0, 5, result);
        if (!array || (*env)->ExceptionCheck(env)) {
            kill(pid, SIGKILL); while (waitpid(pid, NULL, 0) < 0 && errno == EINTR) {}
            goto cleanup;
        }
        pairs[0][1] = pairs[1][0] = pairs[2][0] = -1;
        pidfd = -1;
        if (have_actions) posix_spawn_file_actions_destroy(&actions);
        if (have_attributes) posix_spawnattr_destroy(&attributes);
        for (int i = 0; i < 3; i++) {
            for (int j = 0; j < 2; j++) if (pairs[i][j] >= 0) close(pairs[i][j]);
            if (supplied[i] >= 0) close(supplied[i]);
        }
        free(executable); free(directory); free_vector(arguments); free_vector(environment);
        return array;
    }
cleanup:
    if (have_actions) posix_spawn_file_actions_destroy(&actions);
    if (have_attributes) posix_spawnattr_destroy(&attributes);
    for (int i = 0; i < 3; i++) {
        for (int j = 0; j < 2; j++) if (pairs[i][j] >= 0) close(pairs[i][j]);
        if (supplied[i] >= 0) close(supplied[i]);
    }
    if (pidfd >= 0) close(pidfd);
    free(executable); free(directory); free_vector(arguments); free_vector(environment);
    if (error) fail(env, error);
    return NULL;
}
JNIEXPORT jintArray JNICALL Java_able_prog_NativeOS_await0(JNIEnv *env, jclass cls, jint pid) {
    siginfo_t info; memset(&info, 0, sizeof info);
    int status; do { status = waitid(P_PID, (id_t)pid, &info, WEXITED | WNOWAIT); } while (status < 0 && errno == EINTR);
    if (status < 0) { fail(env, errno); return NULL; }
    jint values[2] = {info.si_code == CLD_EXITED ? info.si_status : -1, info.si_code == CLD_EXITED ? 0 : info.si_status};
    jintArray result = (*env)->NewIntArray(env, 2);
    if (result) (*env)->SetIntArrayRegion(env, result, 0, 2, values);
    return result;
}
JNIEXPORT void JNICALL Java_able_prog_NativeOS_reap0(JNIEnv *env, jclass cls, jint pid) {
    int result; do { result = waitpid(pid, NULL, WNOHANG); } while (result < 0 && errno == EINTR);
    if (result != pid) fail(env, result < 0 ? errno : EAGAIN);
}
JNIEXPORT void JNICALL Java_able_prog_NativeOS_signal0(JNIEnv *env, jclass cls, jint pid, jint pidfd, jint signal) {
#ifdef SYS_pidfd_send_signal
    if (pidfd >= 0) {
        if (syscall(SYS_pidfd_send_signal, pidfd, signal, NULL, 0) < 0) fail(env, errno);
        return;
    }
#endif
    /* Java serializes this call with reaping, so an owned PID cannot be reused. */
    if (kill(pid, signal) < 0) fail(env, errno);
}
JNIEXPORT jboolean JNICALL Java_able_prog_NativeOS_tty0(JNIEnv *env, jclass cls, jint fd) { return isatty(fd) == 1 ? JNI_TRUE : JNI_FALSE; }
JNIEXPORT jbyteArray JNICALL Java_able_prog_NativeOS_termios0(JNIEnv *env, jclass cls, jint fd) {
    struct termios state;
    if (tcgetattr(fd, &state) < 0) { fail(env, errno); return NULL; }
    jbyteArray result = (*env)->NewByteArray(env, sizeof state);
    if (result) (*env)->SetByteArrayRegion(env, result, 0, sizeof state, (const jbyte *)&state);
    return result;
}
JNIEXPORT void JNICALL Java_able_prog_NativeOS_raw0(JNIEnv *env, jclass cls, jint fd) {
    struct termios state;
    if (tcgetattr(fd, &state) < 0) { fail(env, errno); return; }
    cfmakeraw(&state); state.c_cc[VMIN] = 1; state.c_cc[VTIME] = 0;
    if (tcsetattr(fd, TCSANOW, &state) < 0) fail(env, errno);
}
JNIEXPORT void JNICALL Java_able_prog_NativeOS_restore0(JNIEnv *env, jclass cls, jint fd, jbyteArray bytes) {
    struct termios state;
    if ((*env)->GetArrayLength(env, bytes) != sizeof state) { fail(env, EINVAL); return; }
    (*env)->GetByteArrayRegion(env, bytes, 0, sizeof state, (jbyte *)&state);
    if (!(*env)->ExceptionCheck(env) && tcsetattr(fd, TCSANOW, &state) < 0) fail(env, errno);
}
JNIEXPORT jintArray JNICALL Java_able_prog_NativeOS_size0(JNIEnv *env, jclass cls, jint fd) {
    struct winsize size;
    if (ioctl(fd, TIOCGWINSZ, &size) < 0) { fail(env, errno); return NULL; }
    jint values[2] = {size.ws_row, size.ws_col};
    jintArray result = (*env)->NewIntArray(env, 2);
    if (result) (*env)->SetIntArrayRegion(env, result, 0, 2, values);
    return result;
}
