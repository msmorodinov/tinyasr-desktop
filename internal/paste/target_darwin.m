#import <AppKit/AppKit.h>
#import <ApplicationServices/ApplicationServices.h>
#import "target_darwin.h"

struct Destination {
    pid_t pid;
    AXUIElementRef window, element;
};

static AXUIElementRef focused(AXUIElementRef app, CFStringRef key) {
    CFTypeRef value = NULL;
    if (AXUIElementCopyAttributeValue(app, key, &value) != kAXErrorSuccess || !value)
        return NULL;
    if (CFGetTypeID(value) == AXUIElementGetTypeID()) return (AXUIElementRef)value;
    CFRelease(value);
    return NULL;
}

void freeDestination(Destination *d) {
    if (!d) return;
    if (d->window) CFRelease(d->window);
    if (d->element) CFRelease(d->element);
    free(d);
}

// Never read the title, screen contents or text in the destination.
Destination *captureDestination(void) {
    @autoreleasepool {
        pid_t pid = NSWorkspace.sharedWorkspace.frontmostApplication.processIdentifier;
        if (pid <= 0 || pid == getpid()) return NULL;
        AXUIElementRef app = AXUIElementCreateApplication(pid);
        if (!app) return NULL;
        AXUIElementSetMessagingTimeout(app, 0.15);
        Destination *d = calloc(1, sizeof(*d));
        if (d) {
            d->pid = pid;
            d->window = focused(app, kAXFocusedWindowAttribute);
            d->element = focused(app, kAXFocusedUIElementAttribute);
            if (!d->window || !d->element ||
                NSWorkspace.sharedWorkspace.frontmostApplication.processIdentifier != pid) {
                freeDestination(d);
                d = NULL;
            }
        }
        CFRelease(app);
        return d;
    }
}

struct SavedBoard {
    CFArrayRef items;
    NSInteger generation;
};

// Keep every item and representation. Refuse to replace unreadable data.
static NSArray *snapshot(NSPasteboard *board) {
    NSArray *items = board.pasteboardItems;
    if (!items && board.types.count) return nil;
    NSMutableArray *result = [NSMutableArray array];
    for (NSPasteboardItem *item in items) {
        NSPasteboardItem *copy = [[NSPasteboardItem alloc] init];
        if (!item.types.count) return nil;
        for (NSPasteboardType type in item.types) {
            NSData *bytes = [item dataForType:type];
            if (!bytes || ![copy setData:bytes forType:type]) return nil;
        }
        [result addObject:copy];
    }
    return result;
}

static int restore(NSPasteboard *board, SavedBoard *saved) {
    int ok = 1;
    if (board.changeCount == saved->generation) {
        NSArray *items = (__bridge NSArray *)saved->items;
        [board prepareForNewContentsWithOptions:NSPasteboardContentsCurrentHostOnly];
        if (items.count) ok = [board writeObjects:items];
    }
    CFRelease(saved->items);
    free(saved);
    return ok;
}

int restoreBoard(SavedBoard *saved) {
    @autoreleasepool { return restore(NSPasteboard.generalPasteboard, saved); }
}

static SavedBoard *stage(NSPasteboard *board, NSString *text) {
    NSInteger before = board.changeCount;
    NSArray *items = snapshot(board);
    NSPasteboardItem *item = [[NSPasteboardItem alloc] init];
    if (!items || !text.length ||
        ![item setString:text forType:NSPasteboardTypeString] ||
        ![item setData:NSData.data forType:@"org.nspasteboard.TransientType"] ||
        board.changeCount != before) return NULL;
    SavedBoard *saved = calloc(1, sizeof(*saved));
    if (!saved) return NULL;
    saved->items = CFBridgingRetain(items);
    saved->generation = [board prepareForNewContentsWithOptions:NSPasteboardContentsCurrentHostOnly];
    if (![board writeObjects:@[item]]) {
        restore(board, saved);
        return NULL;
    }
    return saved;
}

SavedBoard *stageText(const char *text) {
    @autoreleasepool {
        return stage(NSPasteboard.generalPasteboard, [NSString stringWithUTF8String:text]);
    }
}

// Recheck before each key pair. PID-directed events cannot fall into another
// application if it takes focus between the final check and event delivery.
int sendToDestination(Destination *d, int key, const uint16_t *units, int length, SavedBoard *saved) {
    @autoreleasepool {
        if (!d) return 0;
        Destination *now = captureDestination();
        int match = now && now->pid == d->pid && CFEqual(now->window, d->window)
            && CFEqual(now->element, d->element);
        freeDestination(now);
        if (!match || (saved && NSPasteboard.generalPasteboard.changeCount != saved->generation))
            return 0;
        CGEventRef down = CGEventCreateKeyboardEvent(NULL, key, true);
        CGEventRef up = CGEventCreateKeyboardEvent(NULL, key, false);
        if (down && up) {
            for (int i = 0; i < 2; ++i) {
                CGEventRef ev = i ? up : down;
                CGEventSetFlags(ev, saved ? kCGEventFlagMaskCommand : 0);
                if (length) CGEventKeyboardSetUnicodeString(ev, length, units);
                CGEventPostToPid(d->pid, ev);
            }
        }
        if (down) CFRelease(down);
        if (up) CFRelease(up);
        return down && up;
    }
}
