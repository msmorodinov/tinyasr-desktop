// Exercise the production helpers on a private board. Never read the general board.
#import "../internal/paste/target_darwin.m"
#include <assert.h>
int main(void) {
    @autoreleasepool {
        NSPasteboard *pb = [NSPasteboard pasteboardWithUniqueName];
        [pb clearContents];
        SavedBoard *s = stage(pb, @"тест");
        assert(s && s->generation == pb.changeCount);
        assert([[pb stringForType:NSPasteboardTypeString] isEqual:@"тест"]);
        assert(restore(pb,s) && pb.pasteboardItems.count == 0);
        NSData *binary = [NSData dataWithBytes:"a\0b" length:3];
        NSPasteboardItem *a = [NSPasteboardItem new], *b = [NSPasteboardItem new];
        [a setData:binary forType:@"com.example.binary"];
        [a setString:@"old" forType:NSPasteboardTypeString];
        [b setString:@"file:///tmp/test" forType:NSPasteboardTypeFileURL];
        assert(([pb writeObjects:@[a,b]]));
        s = stage(pb, @"тест");
        assert(s && restore(pb,s));
        assert(pb.pasteboardItems.count == 2);
        assert([[pb.pasteboardItems[0] dataForType:@"com.example.binary"] isEqual:binary]);
        assert([[pb.pasteboardItems[0] stringForType:NSPasteboardTypeString] isEqual:@"old"]);
        assert([[pb.pasteboardItems[1] stringForType:NSPasteboardTypeFileURL] isEqual:@"file:///tmp/test"]);
        s = stage(pb, @"тест");
        [pb clearContents];
        assert([pb setString:@"new" forType:NSPasteboardTypeString]);
        assert(s && restore(pb,s));
        assert([[pb stringForType:NSPasteboardTypeString] isEqual:@"new"]);
        [pb releaseGlobally];
        puts("Private pasteboard: passed");
    }
}
