#include <stdint.h>
typedef struct Destination Destination;
typedef struct SavedBoard SavedBoard;
Destination *captureDestination(void);
void freeDestination(Destination *);
int sendToDestination(Destination *, int key, const uint16_t *, int length, SavedBoard *);
SavedBoard *stageText(const char *);
int restoreBoard(SavedBoard *);
