-- Sample data for manual tests: ten real Open Library books and their reviews.
-- Loaded by './run.sh seed'. The book data was copied from Open Library, so
-- loading it needs no call. Running it again restores the sample rows and
-- leaves any other row alone.

SET NAMES utf8mb4;

INSERT INTO cached_books (openlibrary_work_id, title, authors, subjects, description, cover_url, enriched_at, unavailable_at, created_at) VALUES
    ('OL66554W', 'Pride and Prejudice',
     '[{"name": "Jane Austen", "birth_date": "December 16, 1775", "death_date": "July 18, 1817"}]',
     '["Fiction, Romance, Historical, Regency", "British and Irish fiction (fictional works by one author)", "Brothers and sisters", "Courtship", "Drama", "English fiction", "English literature", "Families", "Family", "Family life"]',
     'Pride and Prejudice is an 1813 novel of manners written by Jane Austen. The novel follows the character development of Elizabeth Bennet, the dynamic protagonist of the book who learns about the repercussions of hasty judgments and comes to appreciate the difference between superficial goodness and actual goodness.

Mr. Bennet, owner of the Longbourn estate in Hertfordshire, has five daughters, but his property is entailed and can only be passed to a male heir. His wife also lacks an inheritance, so his family faces becoming very poor upon his death. Thus, it is imperative that at least one of the girls marry well to support the others, which is a motivation that drives the plot.',
     'https://covers.openlibrary.org/b/id/14348537-M.jpg', UTC_TIMESTAMP(6), NULL, UTC_TIMESTAMP(6)),
    ('OL1168083W', '1984',
     '[{"name": "George Orwell", "birth_date": "", "death_date": ""}]',
     '["futurology", "censorship", "surveillance", "rebels", "sting operations", "historical negationism", "memory holes", "thoughtcrime", "Outer Party", "resistance movements"]',
     'One of the most celebrated classics of the twentieth century, this cautionary tale of a man trapped under the gaze of an authoritarian state is more relevant now than ever before. Winston Smith works in the Ministry of Truth-or Minitrue as it is called in Newspeak-where he alters newspapers and reports to follow the arbitrary dictates of Big Brother''s propaganda. Beneath his outward conformity, however, Winston dreams of sharing his treasonable thoughts and breaking through the loneliness in which he lives. Thus, he takes his first dangerous steps, writing a diary of his doubts and then falling in love with a woman of the Party, the beautiful and brave Julia. They know their love is doomed, but Julia says, "They can make you say anything-anything-but they can''t make you believe it." But in Oceania, there is no possibility of solidarity, rebellion, or love-and the Party can reach anywhere. 

1984 is one of the greatest political novels of the last century, capable of shaking our conscience with its visionary nature. It is both a denunciation of totalitarianism and a strenuous defense of individual integrity. The entire novel focuses on the contradictions of power, the conflict between the individual and society, and the deceptions of utopia. Never before, in the age of the Internet, has it been so surprisingly relevant.',
     'https://covers.openlibrary.org/b/id/9267242-M.jpg', UTC_TIMESTAMP(6), NULL, UTC_TIMESTAMP(6)),
    ('OL27482W', 'The Hobbit',
     '[{"name": "J.R.R. Tolkien", "birth_date": "3 January 1892", "death_date": "2 September 1973"}]',
     '["Fantasy", "Arkenstone", "Battle of Five Armies", "invisibility", "thrushes", "hobbits", "wizards", "dwarves", "elves", "trolls"]',
     'The Hobbit is a tale of high adventure, undertaken by a company of dwarves in search of dragon-guarded gold. A reluctant partner in this perilous quest is Bilbo Baggins, a comfort-loving unambitious hobbit, who surprises even himself by his resourcefulness and skill as a burglar.

Encounters with trolls, goblins, dwarves, elves, and giant spiders, conversations with the dragon, Smaug, and a rather unwilling presence at the Battle of Five Armies are just some of the adventures that befall Bilbo.

Bilbo Baggins has taken his place among the ranks of the immortals of children’s fiction. Written by Professor Tolkien for his children, The Hobbit met with instant critical acclaim when published.',
     'https://covers.openlibrary.org/b/id/14627509-M.jpg', UTC_TIMESTAMP(6), NULL, UTC_TIMESTAMP(6)),
    ('OL102749W', 'Moby Dick',
     '[{"name": "Herman Melville", "birth_date": "1 August 1819", "death_date": "28 September 1891"}]',
     '["American Sea stories", "Mentally ill", "Whaling", "Science Fiction & Fantasy", "Whales", "great_books_of_the_western_world", "Translations into French", "Literature", "Captain Ahab (Fictitious character)", "American Adventure stories"]',
     '"Command the murderous chalices! Drink ye harpooners! Drink and swear, ye men that man the deathful whaleboat''s bow -- Death to Moby Dick!" So Captain Ahab binds his crew to fulfil his obsession -- the destruction of the great white whale. Under his lordly but maniacal command the Pequod''s commercial mission is perverted to one of vengeance. To Ahab, the monster that destroyed his body is not a creature, but the symbol of "some unknown but still reasoning thing." Uncowed by natural disasters, ill omens, even death, Ahab urges his ship towards "the undeliverable, nameless perils of the whale."',
     'https://covers.openlibrary.org/b/id/10544254-M.jpg', UTC_TIMESTAMP(6), NULL, UTC_TIMESTAMP(6)),
    ('OL450063W', 'Frankenstein; or, The Modern Prometheus',
     '[{"name": "Mary Shelley", "birth_date": "30 August 1797", "death_date": "1 February 1851"}]',
     '["Frankenstein (Fictitious character)", "Frankenstein''s monster (Fictitious character)", "Fiction", "Victor Frankenstein (Fictitious character)", "Scientists", "Monsters", "Fiction, horror", "Frankenstein (fictitious character), fiction", "Physicians, fiction", "British fiction (fictional works by one author)"]',
     '*Frankenstein; or, The Modern Prometheus* is an 1818 novel written by English author Mary Shelley. Frankenstein tells the story of Victor Frankenstein, a young scientist who creates a sapient creature in an unorthodox scientific experiment. Shelley started writing the story when she was 18, and the first edition was published anonymously in London on 1 January 1818, when she was 20. Her name first appeared in the second edition, which was published in Paris in 1821.',
     'https://covers.openlibrary.org/b/id/12356249-M.jpg', UTC_TIMESTAMP(6), NULL, UTC_TIMESTAMP(6)),
    ('OL85892W', 'Dracula',
     '[{"name": "Bram Stoker", "birth_date": "1847", "death_date": "1912"}]',
     '["English literature", "Fiction", "Horror", "Horror stories", "Horror tales", "Monsters", "Thriller", "Vampires", "Vampires in literature", "Horror fiction"]',
     'In the story, a couple and their friends are tormented by Count Dracula—a supernatural, blood-drinking entity bound by a contagious curse—who intends to leave his secluded castle in Transylvania for the bustling London of the 19th century. With the help of Professor Van Helsing, the group sets out to confront the undead, despite all the dangers such an offensive will entail.',
     'https://covers.openlibrary.org/b/id/12216503-M.jpg', UTC_TIMESTAMP(6), NULL, UTC_TIMESTAMP(6)),
    ('OL468431W', 'The Great Gatsby',
     '[{"name": "F. Scott Fitzgerald", "birth_date": "24 September 1896", "death_date": "21 December 1940"}]',
     '["Married people, fiction", "American fiction (fictional works by one author)", "Fiction, psychological", "Long island (n.y.), fiction", "Fiction", "Rich people", "Mistresses", "Married women", "Traffic accidents", "First loves"]',
     'Here is a novel, glamorous, ironical, compassionate – a marvelous fusion into unity of the curious incongruities of the life of the period – which reveals a hero like no other – one who could live at no other time and in no other place. But he will live as a character, we surmise, as long as the memory of any reader lasts.

"There was something gorgeous about him, some heightened sensitivity to the promises of life.... It was an extraordinary gift for hope, a romantic readiness such as I have never found in any other person and which it is not likely I shall ever find again."

It is the story of this Jay Gatsby who came so mysteriously to West Egg, of his sumptuous entertainments, and of his love for Daisy Buchanan – a story that ranges from pure lyrical beauty to sheer brutal realism, and is infused with a sense of the strangeness of human circumstance in a heedless universe.

It is a magical, living book, blended of irony, romance, and mysticism.

\\--first edition jacket

---

Also contained in:

- [The Fitzgerald Reader](https://openlibrary.org/works/OL468551W/The_Fitzgerald_Reader)
- [Three Novels of F. Scott Fitzgerald](https://openlibrary.org/works/OL468557W)',
     'https://covers.openlibrary.org/b/id/10590366-M.jpg', UTC_TIMESTAMP(6), NULL, UTC_TIMESTAMP(6)),
    ('OL3140822W', 'To Kill a Mockingbird',
     '[{"name": "Harper Lee", "birth_date": "28 April 1926", "death_date": "19 February 2016"}]',
     '["fiction", "fiction classics", "contemporary fiction", "racial segregation", "mob mentality", "Southern Gothic", "southern life", "racial injustice", "class", "compassion"]',
     'One of the best-loved stories of all time, To Kill a Mockingbird has been translated into more than 40 languages, sold more than 30 million copies worldwide, served as the basis for an enormously popular motion picture, and voted one of the best novels of the 20th century by librarians across the United States. A gripping, heart-wrenching, and wholly remarkable tale of coming-of-age in a South poisoned by virulent prejudice, it views a world of great beauty and savage inequities through the eyes of a young girl, as her father -- a crusading local lawyer -- risks everything to defend a black man unjustly accused of a terrible crime.

Lawyer Atticus Finch defends Tom Robinson -- a black man charged with the rape of a white girl. Writing through the young eyes of Finch''s children Scout and Jem, Harper Lee explores with rich humor and unswerving honesty the irrationality of adult attitudes toward race and class in small-town Alabama during the mid-1930s Depression years. The conscience of a town steeped in prejudice, violence, and hypocrisy is pricked by the stamina and quiet heroism of one man''s struggle for justice. But the weight of history will only tolerate so much.

---

Also contained in:

- [Best Sellers from Reader''s Digest Condensed Books](https://openlibrary.org/works/OL16035425W)',
     'https://covers.openlibrary.org/b/id/14351077-M.jpg', UTC_TIMESTAMP(6), NULL, UTC_TIMESTAMP(6)),
    ('OL27448W', 'The Lord of the Rings',
     '[{"name": "J.R.R. Tolkien", "birth_date": "3 January 1892", "death_date": "2 September 1973"}]',
     '["The Lord of the Rings", "Fiction", "Ficción", "English Fantasy fiction", "Ficción fantástica inglesa", "Fantasy fiction", "Open Library Staff Picks", "Middle Earth (Imaginary place)", "Fiction, fantasy, epic", "Middle earth (imaginary place), fiction"]',
     'Originally published from 1954 through 1956, J.R.R. Tolkien''s richly complex series ushered in a new age of epic adventure storytelling. A philologist and illustrator who took inspiration from his work, Tolkien invented the modern heroic quest novel from the ground up, creating not just a world, but a domain, not just a lexicon, but a language, that would spawn countless imitators and lead to the inception of the epic fantasy genre. Today, THE LORD OF THE RINGS is considered "the most influential fantasy novel ever written." (THE ENCYCLOPEDIA OF FANTASY)

During his travels across Middle-earth, the hobbit Bilbo Baggins had found the Ring. But the simple band of gold was far from ordinary; it was in fact the One Ring - the greatest of the ancient Rings of Power. Sauron, the Dark Lord, had infused it with his own evil magic, and when it was lost, he was forced to flee into hiding.

But now Sauron''s exile has ended and his power is spreading anew, fueled by the knowledge that his treasure has been found. He has gathered all the Great Rings to him, and will stop at nothing to reclaim the One that will complete his dominion. The only way to stop him is to cast the Ruling Ring deep into the Fire-Mountain at the heart of the land of Mordor--Sauron''s dark realm.

Fate has placed the burden in the hands of Frodo Baggins, Bilbo''s heir...and he is resolved to bear it to its end. Or his own.

---

**Contains**

- [The Fellowship of the Ring](https://openlibrary.org/works/OL14933414W/The_Fellowship_of_the_Ring)
- [The Two Towers](https://openlibrary.org/works/OL27479W/The_Two_Towers)
- [The Return of the King](https://openlibrary.org/works/OL27516W/The_Return_of_the_King)
- [The Lord of the Rings \\[2/2\\]](https://openlibrary.org/works/OL27306128W)
- [The Lord of the Rings \\[1/6\\]](https://openlibrary.org/works/OL24170898W)
- [The Lord of the Rings \\[1/9\\]](https://openlibrary.org/works/OL27305953W)
- [The Lord of the Rings \\[2/9\\]](https://openlibrary.org/works/OL27305892W)
- [The Lord of the Rings \\[3/9\\]](https://openlibrary.org/works/OL27306048W)',
     'https://covers.openlibrary.org/b/id/14625765-M.jpg', UTC_TIMESTAMP(6), NULL, UTC_TIMESTAMP(6)),
    ('OL262421W', 'The Adventures of Sherlock Holmes [12 stories]',
     '[{"name": "Arthur Conan Doyle", "birth_date": "1859-05-22", "death_date": "1930-07-07"}]',
     '["Classic Literature", "Murder", "Mystery", "Conclusions", "amorality", "Anglo-Saxons", "Apaces", "aristocracy", "banks", "barques"]',
     'The Adventures of Sherlock Holmes is a collection of twelve short stories by Arthur Conan Doyle, first published on 14 October 1892. It contains the earliest short stories featuring the consulting detective Sherlock Holmes, which had been published in twelve monthly issues of The Strand Magazine from July 1891 to June 1892. The stories are collected in the same sequence, which is not supported by any fictional chronology. The only characters common to all twelve are Holmes and Dr. Watson and all are related in first-person narrative from Watson''s point of view.

Contains:
[Scandal in Bohemia](https://openlibrary.org/works/OL14930611W/A_Scandal_in_Bohemia)
[Red-headed League](https://openlibrary.org/works/OL14930336W/The_Red-Headed_League)
[Case of Identity](https://openlibrary.org/works/OL14929939W/A_Case_of_Identity)
[Boscombe Valley Mystery](https://openlibrary.org/works/OL18495288W/The_Boscombe_Valley_Mystery)
[Five Orange Pips](https://openlibrary.org/works/OL1518120W/Five_Orange_Pips)
[Man with the Twisted Lip](https://openlibrary.org/works/OL14930258W/The_Man_With_the_Twisted_Lip)
[Adventure of the Blue Carbuncle](https://openlibrary.org/works/OL1518317W/Adventure_of_the_Blue_Carbuncle)
[Adventure of the Speckled Band](https://openlibrary.org/works/OL262561W/Adventure_of_the_Speckled_Band)
[Adventure of the Engineer''s Thumb](https://openlibrary.org/works/OL1518318W/Adventure_of_the_Engineer''s_Thumb)
[Adventure of the Noble Bachelor](https://openlibrary.org/works/OL14929841W/Adventure_of_the_Noble_Bachelor)
[Adventure of the Beryl Coronet](https://openlibrary.org/works/OL14929825W/Adventure_of_the_Beryl_Coronet)
[Adventure of the Copper Beeches](https://openlibrary.org/works/OL1518116W/Adventure_of_the_Copper_Beeches)

---

Also contained in:

- [Adventures and Memoirs of Sherlock Holmes](https://openlibrary.org/works/OL1518128W)
- [Adventures of Sherlock Holmes](https://openlibrary.org/works/OL20624138W)
- [Celebrated Cases of Sherlock Holmes](https://openlibrary.org/works/OL16076930W)
- [Complete Sherlock Holmes](https://openlibrary.org/works/OL18188824W)
- [Complete Sherlock Holmes: Volume I](https://openlibrary.org/works/OL14929975W)
- [Illustrated Sherlock Holmes](https://openlibrary.org/works/OL1518342W)
- [Obras completas de Conan Doyle: II](https://openlibrary.org/works/OL20787319W)
- [Original Illustrated Sherlock Holmes](https://openlibrary.org/works/OL262528W)
- [Original Illustrated ''Strand'' Sherlock Holmes](https://openlibrary.org/works/OL262529W)
- [Short Stories](https://openlibrary.org/works/OL18188661W)
- [Works](https://openlibrary.org/works/OL16173818W)
- [Works](https://openlibrary.org/works/OL14930383W)',
     'https://covers.openlibrary.org/b/id/6717853-M.jpg', UTC_TIMESTAMP(6), NULL, UTC_TIMESTAMP(6)),
    ('OL99999999W', NULL, NULL, NULL, NULL, NULL, NULL, UTC_TIMESTAMP(6), UTC_TIMESTAMP(6))
ON DUPLICATE KEY UPDATE
    title = VALUES(title), authors = VALUES(authors), subjects = VALUES(subjects),
    description = VALUES(description), cover_url = VALUES(cover_url),
    enriched_at = VALUES(enriched_at), unavailable_at = VALUES(unavailable_at);

INSERT INTO book_reviews (id, openlibrary_work_id, review_text, score, status, failure_reason, created_at, updated_at) VALUES
    ('01934b00-0000-7000-8000-000000000001', 'OL66554W', 'Witty and sharp. Elizabeth Bennet is one of the best characters ever written.', 9, 'COMPLETED', NULL, UTC_TIMESTAMP(6) - INTERVAL 14 DAY, UTC_TIMESTAMP(6) - INTERVAL 14 DAY),
    ('01934b00-0000-7000-8000-000000000002', 'OL66554W', 'A bit slow in the middle, but the dialogue is a joy.', 7, 'COMPLETED', NULL, UTC_TIMESTAMP(6) - INTERVAL 13 DAY, UTC_TIMESTAMP(6) - INTERVAL 13 DAY),
    ('01934b00-0000-7000-8000-000000000003', 'OL1168083W', 'Chilling, and more relevant every year.', 10, 'COMPLETED', NULL, UTC_TIMESTAMP(6) - INTERVAL 12 DAY, UTC_TIMESTAMP(6) - INTERVAL 12 DAY),
    ('01934b00-0000-7000-8000-000000000004', 'OL1168083W', 'Important, but bleak. I needed a break after reading it.', 7, 'COMPLETED', NULL, UTC_TIMESTAMP(6) - INTERVAL 11 DAY, UTC_TIMESTAMP(6) - INTERVAL 11 DAY),
    ('01934b00-0000-7000-8000-000000000005', 'OL27482W', 'A perfect adventure, for children and adults alike.', 9, 'COMPLETED', NULL, UTC_TIMESTAMP(6) - INTERVAL 10 DAY, UTC_TIMESTAMP(6) - INTERVAL 10 DAY),
    ('01934b00-0000-7000-8000-000000000006', 'OL102749W', 'The chapters on whales are long, the hunt is unforgettable.', 6, 'COMPLETED', NULL, UTC_TIMESTAMP(6) - INTERVAL 9 DAY, UTC_TIMESTAMP(6) - INTERVAL 9 DAY),
    ('01934b00-0000-7000-8000-000000000007', 'OL450063W', 'Much more tragic and thoughtful than the films suggest.', 8, 'COMPLETED', NULL, UTC_TIMESTAMP(6) - INTERVAL 8 DAY, UTC_TIMESTAMP(6) - INTERVAL 8 DAY),
    ('01934b00-0000-7000-8000-000000000008', 'OL85892W', 'The letters and diaries build the tension beautifully.', 8, 'COMPLETED', NULL, UTC_TIMESTAMP(6) - INTERVAL 7 DAY, UTC_TIMESTAMP(6) - INTERVAL 7 DAY),
    ('01934b00-0000-7000-8000-000000000009', 'OL468431W', 'Short, elegant and sad. The ending stays with you.', 9, 'COMPLETED', NULL, UTC_TIMESTAMP(6) - INTERVAL 6 DAY, UTC_TIMESTAMP(6) - INTERVAL 6 DAY),
    ('01934b00-0000-7000-8000-000000000010', 'OL3140822W', 'A moving story about justice, told through a child''s eyes.', 10, 'COMPLETED', NULL, UTC_TIMESTAMP(6) - INTERVAL 5 DAY, UTC_TIMESTAMP(6) - INTERVAL 5 DAY),
    ('01934b00-0000-7000-8000-000000000011', 'OL27448W', 'Long, but every page is worth it.', 10, 'COMPLETED', NULL, UTC_TIMESTAMP(6) - INTERVAL 4 DAY, UTC_TIMESTAMP(6) - INTERVAL 4 DAY),
    ('01934b00-0000-7000-8000-000000000012', 'OL27448W', 'Too many songs for my taste, still a masterpiece.', 8, 'COMPLETED', NULL, UTC_TIMESTAMP(6) - INTERVAL 3 DAY, UTC_TIMESTAMP(6) - INTERVAL 3 DAY),
    ('01934b00-0000-7000-8000-000000000013', 'OL262421W', 'Great stories. The Red-Headed League is my favourite.', 9, 'COMPLETED', NULL, UTC_TIMESTAMP(6) - INTERVAL 2 DAY, UTC_TIMESTAMP(6) - INTERVAL 2 DAY),
    ('01934b00-0000-7000-8000-000000000014', 'OL262421W', 'Clever mysteries, easy to read one at a time.', 8, 'COMPLETED', NULL, UTC_TIMESTAMP(6) - INTERVAL 1 DAY, UTC_TIMESTAMP(6) - INTERVAL 1 DAY),
    ('01934b00-0000-7000-8000-000000000015', 'OL99999999W', 'I wanted to review a book that is gone.', 5, 'FAILED', 'book no longer available on Open Library', UTC_TIMESTAMP(6), UTC_TIMESTAMP(6))
ON DUPLICATE KEY UPDATE
    openlibrary_work_id = VALUES(openlibrary_work_id), review_text = VALUES(review_text), score = VALUES(score),
    status = VALUES(status), failure_reason = VALUES(failure_reason),
    created_at = VALUES(created_at), updated_at = VALUES(updated_at);
