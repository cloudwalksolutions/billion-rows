module MainSpec where

import Test.Hspec
import Main
import Data.List (sortBy)
import qualified Data.Map.Strict as Map
import qualified Data.Text as T
import qualified Data.Vector as V
import qualified Data.ByteString.Lazy as BL
import qualified Data.Csv as Csv
import qualified Data.Text.Encoding as TE

main :: IO ()
main = hspec spec

spec :: Spec
spec = do
  describe "parseRow" $ do
    it "parses a valid CSV row correctly" $ do
      let row = V.fromList [BL.empty, BL.empty, BL.pack (map (fromIntegral . fromEnum) "Region1"), BL.empty, BL.pack (map (fromIntegral . fromEnum) "10"), BL.pack (map (fromIntegral . fromEnum) "20.5")]
      parseRow row `shouldBe` Just (T.pack "Region1", 10, 20.5)

    it "returns Nothing for an invalid CSV row" $ do
      let row = V.fromList [BL.empty, BL.empty, BL.pack (map (fromIntegral . fromEnum) "Region1"), BL.empty, BL.pack (map (fromIntegral . fromEnum) "invalid"), BL.pack (map (fromIntegral . fromEnum) "20.5")]
      parseRow row `shouldBe` Nothing

  describe "processCSV" $ do
    it "aggregates revenue correctly from a CSV file" $ do
      let csvData = "Region1,10,20.5\nRegion2,5,15.0\nRegion1,5,20.5"
      result <- processCSVFromString csvData
      result `shouldBe` Map.fromList [(T.pack "Region1", 410.0), (T.pack "Region2", 75.0)]

  describe "displayResults" $ do
    it "sorts the results by revenue in descending order" $ do
      let salesData = Map.fromList [(T.pack "Region1", 100.0), (T.pack "Region2", 200.0)]
      let sortedResults = sortSalesData salesData
      sortedResults `shouldBe` [(T.pack "Region2", 200.0), (T.pack "Region1", 100.0)]

-- Helper function to process CSV data from a string
processCSVFromString :: String -> IO SalesData
processCSVFromString csvData =
  case Csv.decode Csv.NoHeader (BL.fromStrict $ TE.encodeUtf8 $ T.pack csvData) of
    Left _ -> return Map.empty
    Right rows -> return $ V.foldl' updateRevenue Map.empty rows
  where
    updateRevenue acc row =
      case parseRow row of
        Just (region, qty, price) -> Map.insertWith (+) region (fromIntegral qty * price) acc
        Nothing -> acc

-- Helper function to sort sales data
sortSalesData :: SalesData -> [(Region, Revenue)]
sortSalesData salesMap =
  sortBy (\(_, rev1) (_, rev2) -> compare rev2 rev1) (Map.toList salesMap)


