# FirmwareBadTipsRespOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BadList** | Pointer to [**[]BadTipsOpenApiVO**](BadTipsOpenApiVO.md) | It contains those models that include that devices in your organization are in bad status, which means the version of the firmware that the devices use are in critical status, or this version is already revoked and can&#39;t download from the Omada Support Website. | [optional] 

## Methods

### NewFirmwareBadTipsRespOpenApiVO

`func NewFirmwareBadTipsRespOpenApiVO() *FirmwareBadTipsRespOpenApiVO`

NewFirmwareBadTipsRespOpenApiVO instantiates a new FirmwareBadTipsRespOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFirmwareBadTipsRespOpenApiVOWithDefaults

`func NewFirmwareBadTipsRespOpenApiVOWithDefaults() *FirmwareBadTipsRespOpenApiVO`

NewFirmwareBadTipsRespOpenApiVOWithDefaults instantiates a new FirmwareBadTipsRespOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBadList

`func (o *FirmwareBadTipsRespOpenApiVO) GetBadList() []BadTipsOpenApiVO`

GetBadList returns the BadList field if non-nil, zero value otherwise.

### GetBadListOk

`func (o *FirmwareBadTipsRespOpenApiVO) GetBadListOk() (*[]BadTipsOpenApiVO, bool)`

GetBadListOk returns a tuple with the BadList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBadList

`func (o *FirmwareBadTipsRespOpenApiVO) SetBadList(v []BadTipsOpenApiVO)`

SetBadList sets BadList field to given value.

### HasBadList

`func (o *FirmwareBadTipsRespOpenApiVO) HasBadList() bool`

HasBadList returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


