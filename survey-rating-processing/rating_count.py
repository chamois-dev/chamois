"""Count survey ratings in local PySpark. Run with --check for the supplied CSV."""

import argparse
import csv
from pathlib import Path
from tempfile import NamedTemporaryFile

from pyspark.sql import SparkSession, Window
from pyspark.sql import functions as F

# Resolve default file paths relative to this script.
BASE = Path(__file__).resolve().parent
OUTPUT = BASE / "output" / "rating_counts" / "rating_counts.csv"
RATINGS = ("Good", "OK", "Poor")
COLUMNS = ["id", "rating", "created_at"]


def read_responses(spark, path):
    # Strip an optional UTF-8 byte order mark so the header matches.
    with path.open(encoding="utf-8-sig", newline="") as file:
        reader = csv.reader(file)
        first = next(reader, None)
        # Rewind if the first row contains data instead of a header.
        if first != COLUMNS:
            file.seek(0)
        records = []
        # Keep the input order so we can identify the first record for each ID.
        for position, row in enumerate(reader, start=1):
            # Each record must have three columns and a nonblank ID.
            if len(row) != 3 or not row[0].strip():
                raise ValueError(f"Record {position}: expected a nonempty ID, rating and timestamp columns")
            records.append((position, *row))

    # An explicit schema also lets Spark handle an empty CSV.
    return spark.createDataFrame(
        records, "row_number LONG, id STRING, rating STRING, created_at STRING"
    )


def summarize(responses):
    # Check the first rating for each ID and mark later records as duplicates.
    order = Window.partitionBy("id").orderBy("row_number")
    # A first rating is valid only if it exactly matches Good, OK, or Poor.
    category = (
        F.when(F.row_number().over(order) > 1, "duplicate")
        .when(F.col("rating").isin(*RATINGS), F.col("rating"))
        .otherwise("invalid")
    )
    # Count each category in Spark before collecting the totals into Python.
    counts = responses.withColumn("category", category).groupBy("category").count()
    return {row.category: row["count"] for row in counts.collect()}


def check_manual_counts(responses, totals):
    # Compare the first 12 records and the full sample with their manual counts.
    original = summarize(responses.filter(F.col("row_number") <= 12))
    checks = [
        ("Table 2", original, {"Good": 5, "OK": 3, "Poor": 2, "duplicate": 1, "invalid": 1}),
        ("Full CSV", totals, {"Good": 14, "OK": 9, "Poor": 7, "duplicate": 3, "invalid": 3}),
    ]
    for name, actual, expected in checks:
        if actual != expected:
            raise ValueError(f"{name}: expected {expected}, got {actual}")
        print(f"{name} manual check: PASS {expected}")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--input", type=Path, default=BASE / "survey_responses.csv",
        help="Local CSV with id, rating, created_at in that order",
    )
    parser.add_argument("--check", action="store_true", help="Compare with manual counts")
    args = parser.parse_args()
    # Run Spark locally with two worker threads.
    spark = (
        SparkSession.builder.master("local[2]")
        .appName("Survey rating count")
        .config("spark.sql.shuffle.partitions", "2")
        .config("spark.ui.enabled", "false")
        .getOrCreate()
    )
    try:
        responses = read_responses(spark, args.input)
        print(f"Input partitions: {responses.rdd.getNumPartitions()}")
        totals = summarize(responses)
        # Include every valid rating in the output, even if its count is zero.
        ratings = {rating: totals.get(rating, 0) for rating in RATINGS}
        print(f"Input rows: {sum(totals.values())}")
        print(f"Duplicate IDs excluded: {totals.get('duplicate', 0)}")
        print(f"Invalid ratings excluded: {totals.get('invalid', 0)}")
        print(f"Valid responses: {sum(ratings.values())}")
        for rating, count in ratings.items():
            print(f"{rating}: {count}")
        if args.check:
            # Stop before saving if the counts differ from the sample totals.
            check_manual_counts(responses, totals)

        OUTPUT.parent.mkdir(parents=True, exist_ok=True)
        # Write to a temporary file before replacing the output CSV.
        with NamedTemporaryFile("w", dir=OUTPUT.parent, newline="", delete=False) as file:
            writer = csv.writer(file)
            writer.writerow(["rating", "count"])
            writer.writerows(ratings.items())
        Path(file.name).replace(OUTPUT)
        print(f"Saved: {OUTPUT}")
    finally:
        # Release Spark resources even if processing fails.
        spark.stop()


if __name__ == "__main__":
    main()
