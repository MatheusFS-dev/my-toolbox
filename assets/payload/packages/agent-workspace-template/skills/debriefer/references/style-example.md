# Style example

The user asked for this answer to be explained in the simplest way, then called
the result perfect. Copy its voice and teaching moves, not its topic or its
exact layout. The notes after it point at each move.

## The answer

The question was whether runs with more augmented samples should train for
the same number of steps, and whether augmented copies should be stored or
made fresh.

> There are two choices. Here they are with a toy example.
>
> **Setup.** You have 2 wolf objects. Each training step, the model looks at a
> batch of 32 samples and updates itself once. The more steps, the more
> practice it gets.
>
> ## Choice 1: how long to train
>
> **Option A, fixed epochs.** An epoch means "go through the whole training set
> once". Say 50 epochs.
> - **Baseline:** 2 samples, so 1 step per epoch, 50 steps total.
> - **M = 100:** 200 samples, so about 6 steps per epoch, 300 steps total.
>
> The augmented model wins. But was it the augmentations, or was it 6 times
> more practice? You can't tell.
>
> **Option B, fixed steps (recommended).** Every model trains for the same S
> steps, say 500.
> - **Baseline:** sees its 2 samples over and over, 500 steps total.
> - **M = 100:** sees 200 different samples, 500 steps total.
>
> Same practice time. If augmentation wins now, it is because the data was
> more varied, and nothing else.
>
> One catch: S must be big enough that even the baseline finishes learning.
> Otherwise the baseline loses just because it was cut short.
>
> ## Choice 2: what M means
>
> **Option A, a fixed pile (M copies).** Before training, make M distorted
> copies of each object and train only on that pile. A small pile means the
> model sees the same copies many times. A large pile means more variety.
>
> **Option B, fresh every time.** Never store copies. Each time an object
> enters a batch, distort it randomly on the spot. Every sample is new, so
> there is no pile size to choose.
>
> **Which one?** If the question is "do augmentations help?", option B is
> simpler and cheaper. Keep option A only if you also want to answer "how many
> augmented copies do I need?", which is a fair question for a rare animal.

## Why it works

- **Scene first.** "You have 2 wolf objects" comes before any concept, and
  every option reuses it.
- **Everyday meaning.** A step is "looks at 32 samples and updates itself
  once", and the intuition is "more steps, more practice".
- **Show, then conclude.** The numbers 50 and 300 come before the lesson.
- **The reader's question out loud.** "Was it the augmentations, or 6 times
  more practice? You can't tell." This replaces the word "confounded".
- **Plain words.** "More varied" instead of "diversity", "cut short" instead
  of "under-converged", "pile" instead of "precomputed augmentation pool".
- **One idea per sentence**, with simple verbs: sees, wins, loses.
- **Back to the goal.** It ends with a clear pick and why it fits the user's
  rare-animal question.
