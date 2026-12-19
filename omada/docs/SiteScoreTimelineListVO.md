# SiteScoreTimelineListVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Scores** | Pointer to [**[]SiteScoreTimelineVO**](SiteScoreTimelineVO.md) | Site health score timeline | [optional] 
**SupportPacketLoss** | Pointer to **bool** | Whether packet loss data is supported | [optional] 

## Methods

### NewSiteScoreTimelineListVO

`func NewSiteScoreTimelineListVO() *SiteScoreTimelineListVO`

NewSiteScoreTimelineListVO instantiates a new SiteScoreTimelineListVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSiteScoreTimelineListVOWithDefaults

`func NewSiteScoreTimelineListVOWithDefaults() *SiteScoreTimelineListVO`

NewSiteScoreTimelineListVOWithDefaults instantiates a new SiteScoreTimelineListVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetScores

`func (o *SiteScoreTimelineListVO) GetScores() []SiteScoreTimelineVO`

GetScores returns the Scores field if non-nil, zero value otherwise.

### GetScoresOk

`func (o *SiteScoreTimelineListVO) GetScoresOk() (*[]SiteScoreTimelineVO, bool)`

GetScoresOk returns a tuple with the Scores field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScores

`func (o *SiteScoreTimelineListVO) SetScores(v []SiteScoreTimelineVO)`

SetScores sets Scores field to given value.

### HasScores

`func (o *SiteScoreTimelineListVO) HasScores() bool`

HasScores returns a boolean if a field has been set.

### GetSupportPacketLoss

`func (o *SiteScoreTimelineListVO) GetSupportPacketLoss() bool`

GetSupportPacketLoss returns the SupportPacketLoss field if non-nil, zero value otherwise.

### GetSupportPacketLossOk

`func (o *SiteScoreTimelineListVO) GetSupportPacketLossOk() (*bool, bool)`

GetSupportPacketLossOk returns a tuple with the SupportPacketLoss field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportPacketLoss

`func (o *SiteScoreTimelineListVO) SetSupportPacketLoss(v bool)`

SetSupportPacketLoss sets SupportPacketLoss field to given value.

### HasSupportPacketLoss

`func (o *SiteScoreTimelineListVO) HasSupportPacketLoss() bool`

HasSupportPacketLoss returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


