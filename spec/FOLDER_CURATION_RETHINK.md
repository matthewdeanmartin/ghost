# Helping Ghost find the right folder

Someone saves a driver installer beside the notes for a field experiment. They want to find it when they set up the instrument again. The same installer on another laptop might belong with the software collection. Windows can identify the package. Ghost has to work out what the person will look for later.

## What reaches Ghost today

Desktop and Downloads each review up to five loose files per daily pass. Go reads short excerpts from text and Word documents. For many other formats Ghost sees only a filename and size. Go rotates through the directory and shows up to eight nonempty folders with up to four example names apiece. Rotation eventually exposes more folders, but the experiment folder and the driver can miss each other every time they come up for review. See [gathering evidence](../src/internal/tidy/curation.go) and [the daily review](../src/internal/ghost/filing.go).

## What Go could supply

- Describe what can be established cheaply. For a driver, give the package type and any available product or publisher metadata, with its source. For an archive, a few bounded member names may reveal the project. Read metadata locally without running the file. When an excerpt is unavailable, say what evidence was available.
- Look across eligible folders before choosing examples for the prompt. Include a folder named in the person's preference, then look for shared project names, instrument numbers or distinctive words in folder contents. Show the matching example. Keep room for rotating alternatives and an empty folder explicitly named by the person.
- Bring related files into the same review when their evidence overlaps. A calibration note mentioning the instrument can make an opaque installer intelligible. Keep the existing small prompt budget. Ghost may split the group, suggest a new folder or leave everything loose.
- Use the household's existing work as evidence. A folder someone already organized can supply an example without asking them to label it. If they volunteer a correction, preserve their wording and scope. Rejecting one proposed move says only that they declined that move.

## Optional help from an inexpensive model

During design, Luna or Haiku could draft a handful of fictional piles, plausible alternative arrangements and short filing preferences. Give the same files two different purposes and ask what evidence a person would need to tell them apart. Inspect the drafts for giveaway filenames and stereotypes such as putting every installer under Software. These are invented examples, never statements about this laptop user's preferences. This requires no training set, bulk labeling or transfer of the user's files to a hosted model.

## What deciding still means

Ghost sees a small set of plausible destinations, the evidence behind each, and the person's words. It proposes the grouping. The person sees the actual names and destination before approving. Go retains responsibility for checking that the approved files still match, avoiding overwrites and recording undo. The filing benchmark is on hold.
