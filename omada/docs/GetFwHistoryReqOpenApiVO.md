# GetFwHistoryReqOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AllSites** | Pointer to **bool** | Query models of all devices in all sites. | [optional] 
**Channel** | Pointer to **int32** | Firmware release channel to query, should be a value as follows: 0(stable), 1(release candidate), 2(early access) | [optional] 
**Models** | Pointer to **string** | Query Device models. | [optional] 
**Sites** | Pointer to **string** | Query models of all devices in specified sites, if allSites &#x3D; true, this field is ignored. | [optional] 

## Methods

### NewGetFwHistoryReqOpenApiVO

`func NewGetFwHistoryReqOpenApiVO() *GetFwHistoryReqOpenApiVO`

NewGetFwHistoryReqOpenApiVO instantiates a new GetFwHistoryReqOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetFwHistoryReqOpenApiVOWithDefaults

`func NewGetFwHistoryReqOpenApiVOWithDefaults() *GetFwHistoryReqOpenApiVO`

NewGetFwHistoryReqOpenApiVOWithDefaults instantiates a new GetFwHistoryReqOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAllSites

`func (o *GetFwHistoryReqOpenApiVO) GetAllSites() bool`

GetAllSites returns the AllSites field if non-nil, zero value otherwise.

### GetAllSitesOk

`func (o *GetFwHistoryReqOpenApiVO) GetAllSitesOk() (*bool, bool)`

GetAllSitesOk returns a tuple with the AllSites field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllSites

`func (o *GetFwHistoryReqOpenApiVO) SetAllSites(v bool)`

SetAllSites sets AllSites field to given value.

### HasAllSites

`func (o *GetFwHistoryReqOpenApiVO) HasAllSites() bool`

HasAllSites returns a boolean if a field has been set.

### GetChannel

`func (o *GetFwHistoryReqOpenApiVO) GetChannel() int32`

GetChannel returns the Channel field if non-nil, zero value otherwise.

### GetChannelOk

`func (o *GetFwHistoryReqOpenApiVO) GetChannelOk() (*int32, bool)`

GetChannelOk returns a tuple with the Channel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannel

`func (o *GetFwHistoryReqOpenApiVO) SetChannel(v int32)`

SetChannel sets Channel field to given value.

### HasChannel

`func (o *GetFwHistoryReqOpenApiVO) HasChannel() bool`

HasChannel returns a boolean if a field has been set.

### GetModels

`func (o *GetFwHistoryReqOpenApiVO) GetModels() string`

GetModels returns the Models field if non-nil, zero value otherwise.

### GetModelsOk

`func (o *GetFwHistoryReqOpenApiVO) GetModelsOk() (*string, bool)`

GetModelsOk returns a tuple with the Models field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModels

`func (o *GetFwHistoryReqOpenApiVO) SetModels(v string)`

SetModels sets Models field to given value.

### HasModels

`func (o *GetFwHistoryReqOpenApiVO) HasModels() bool`

HasModels returns a boolean if a field has been set.

### GetSites

`func (o *GetFwHistoryReqOpenApiVO) GetSites() string`

GetSites returns the Sites field if non-nil, zero value otherwise.

### GetSitesOk

`func (o *GetFwHistoryReqOpenApiVO) GetSitesOk() (*string, bool)`

GetSitesOk returns a tuple with the Sites field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSites

`func (o *GetFwHistoryReqOpenApiVO) SetSites(v string)`

SetSites sets Sites field to given value.

### HasSites

`func (o *GetFwHistoryReqOpenApiVO) HasSites() bool`

HasSites returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


